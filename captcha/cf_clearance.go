package captcha

import (
	"GMMTVForm/common"
	"GMMTVForm/session"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"GMMTVForm/model"

	chttp "github.com/wangluozhe/chttp"
)

// CapSolver 的 Cloudflare Challenge 任务（AntiCloudflareTask）配置。
//
// 两个必填项需要你补上：
//   - capSolverAPIKey：CapSolver 的 clientKey。
//   - cfProxy：静态/粘性代理（AntiCloudflareTask 必填），格式 ip:port:user:pass
//     或 user:pass@ip:port；如果 CapSolver 后台已把你的出口 IP 加入白名单，则填 ip:port。
const (
	capSolverAPIKey = common.CapSolverAPIKey
	capSolverHost   = common.CapSolverHost

	// cfTargetURL 是要解的站点地址，cf_clearance 会绑定到 register.gmm-tv.com 这个域。
	cfTargetURL = common.CfTargetURL
	cfProxy     = common.CfProxy

	// cfUserAgent 必须与项目实际请求目标站时携带的 User-Agent 一致，
	// 否则解出的 cf_clearance 与请求指纹不匹配会被 Cloudflare 拒绝。
	// 该值与 common/headers/*_header.json 里的 user-agent 保持一致。
	cfUserAgent = common.UserAgent
)

const (
	capSolverPollInterval = 2 * time.Second
	capSolverPollTimeout  = 120 * time.Second
)

// cloudflareTask 是 createTask 的 task 对象，字段名与 CapSolver 文档一致。
type cloudflareTask struct {
	Type       string `json:"type"`                // 固定为 AntiCloudflareTask
	WebsiteURL string `json:"websiteURL"`          // 目标页面地址
	Proxy      string `json:"proxy"`               // 必填
	UserAgent  string `json:"userAgent,omitempty"` // 可选，与请求站点时一致
	HTML       string `json:"html,omitempty"`      // 可选，403 "Just a moment" 页面的源码
}

// CloudflareClearance 是解出结果里实际要用的字段。
type CloudflareClearance struct {
	CfClearance string // solution.cookies.cf_clearance
	Token       string // solution.token（与 cf_clearance 同值）
	UserAgent   string // solution.userAgent，请求站点时应保持一致
}

// capSolverResponse 同时用于 createTask 与 getTaskResult，两者共用字段。
type capSolverResponse struct {
	ErrorID          int               `json:"errorId"`
	ErrorCode        string            `json:"errorCode"`
	ErrorDescription string            `json:"errorDescription"`
	TaskID           string            `json:"taskId"`
	Status           string            `json:"status"`
	Solution         capSolverSolution `json:"solution"`
}

type capSolverSolution struct {
	Cookies   map[string]string `json:"cookies"`
	Token     string            `json:"token"`
	UserAgent string            `json:"userAgent"`
}

// SolveCFClearance 通过 CapSolver 解出 cf_clearance，并写入每个用户的 Session Cookie。
//
// cf_clearance 绑定的是代理出口 IP + User-Agent，所有用户共用同一个代理时解一次即可。
func SolveCFClearance(ctx context.Context, users *model.UsersInfo) error {
	if users == nil {
		return fmt.Errorf("用户信息未初始化")
	}

	solved := 0
	for i, user := range users.Users {
		if user == nil || user.Session == nil {
			continue
		}
		// Step 1: fetch the 403 challenge page with the Go client. This exact
		// HTML is what CapSolver solves and what the md/mdrd POST answers.
		challengeHTML, challenged, err := session.FetchCFChallenge(ctx, user)
		if err != nil {
			return fmt.Errorf("[用户 %s] 获取 Cloudflare 挑战页失败: %w", user.Email, err)
		}
		if !challenged {
			log.Printf("[用户 %s] 当前无需 Cloudflare 挑战", user.Email)
			continue
		}

		proxy := ""
		if common.IsProxy {
			proxy = common.ProxyHttps[i]
			proxy = strings.TrimPrefix(strings.ReplaceAll(proxy, "socks5://", ""), "http://")
			proxy = strings.TrimPrefix(proxy, "https://")
		}

		// Step 2: hand the same challenge HTML to CapSolver.
		cc, err := solveCloudflareChallenge(ctx, cloudflareTask{
			Type:       "AntiCloudflareTask",
			WebsiteURL: cfTargetURL,
			Proxy:      proxy,
			UserAgent:  cfUserAgent,
			HTML:       challengeHTML,
		})
		if err != nil {
			return err
		}

		u := &url.URL{Scheme: "https", Host: "register.gmm-tv.com"}
		cookie := &http.Cookie{
			Name:   "cf_clearance",
			Value:  cc.CfClearance,
			Domain: "gmm-tv.com",
			Path:   "/",
			Secure: true,
		}

		if cc.UserAgent != "" {
			if user.Session.Headers == nil {
				user.Session.Headers = &chttp.Header{}
			}
			user.Session.Headers.Set("User-Agent", cc.UserAgent)
		}
		if jar := user.Session.Cookies; jar != nil {
			// The browser sends the trace probe before the real clearance; add
			// it first so the cookie jar keeps that order.
			probe := &http.Cookie{
				Name:   "cf_clearance",
				Value:  "invalid_trace_probe",
				Domain: "register.gmm-tv.com",
				Path:   "/",
				Secure: true,
			}
			common.SetCookies(jar, u, []*http.Cookie{probe})
			common.SetCookies(jar, u, []*http.Cookie{cookie})
		}

		// Step 3: immediately answer the same challenge with md/mdrd.
		if err := session.SolveCFChallenge(ctx, user, challengeHTML); err != nil {
			return fmt.Errorf("[用户 %s] %w", user.Email, err)
		}
		solved++
		log.Printf("[用户 %s] 已解出 cf_clearance 并提交挑战: %s...", user.Email, truncate(cc.CfClearance, 24))
	}
	if solved == 0 {
		log.Printf("所有用户当前都无需 Cloudflare 挑战")
	}
	return nil
}

// solveCloudflareChallenge 是 CapSolver AntiCloudflareTask 的最小封装：
// createTask 建任务，再轮询 getTaskResult 直到 ready。
func solveCloudflareChallenge(ctx context.Context, task cloudflareTask) (*CloudflareClearance, error) {
	if task.Type == "" {
		task.Type = "AntiCloudflareTask"
	}
	if strings.TrimSpace(capSolverAPIKey) == "" {
		return nil, fmt.Errorf("未配置 CapSolver API Key（captcha/cf_clearance.go 的 capSolverAPIKey）")
	}
	if strings.TrimSpace(task.WebsiteURL) == "" {
		return nil, fmt.Errorf("AntiCloudflareTask 缺少 websiteURL")
	}
	if strings.TrimSpace(task.Proxy) == "" {
		return nil, fmt.Errorf("AntiCloudflareTask 需要代理（cfProxy）")
	}

	taskID, err := capSolverCreateTask(ctx, task)
	if err != nil {
		return nil, err
	}
	return capSolverPollResult(ctx, taskID)
}

func capSolverCreateTask(ctx context.Context, task cloudflareTask) (string, error) {
	resp, err := capSolverPost(ctx, "/createTask", map[string]any{
		"clientKey": capSolverAPIKey,
		"task":      task,
	})
	if err != nil {
		return "", err
	}
	if resp.ErrorID != 0 {
		return "", fmt.Errorf("CapSolver createTask 失败: %s (%s)", resp.ErrorDescription, resp.ErrorCode)
	}
	if resp.TaskID == "" {
		return "", fmt.Errorf("CapSolver createTask 未返回 taskId")
	}
	return resp.TaskID, nil
}

func capSolverPollResult(ctx context.Context, taskID string) (*CloudflareClearance, error) {
	deadline := time.Now().Add(capSolverPollTimeout)
	for {
		resp, err := capSolverPost(ctx, "/getTaskResult", map[string]any{
			"clientKey": capSolverAPIKey,
			"taskId":    taskID,
		})
		if err != nil {
			return nil, err
		}
		if resp.ErrorID != 0 {
			return nil, fmt.Errorf("CapSolver getTaskResult 失败: %s (%s)", resp.ErrorDescription, resp.ErrorCode)
		}

		switch resp.Status {
		case "ready":
			cf := resp.Solution.Cookies["cf_clearance"]
			if cf == "" {
				cf = resp.Solution.Token // 文档里 token 与 cf_clearance 同值
			}
			if cf == "" {
				return nil, fmt.Errorf("CapSolver 返回空 cf_clearance")
			}
			return &CloudflareClearance{
				CfClearance: cf,
				Token:       resp.Solution.Token,
				UserAgent:   resp.Solution.UserAgent,
			}, nil
		case "failed":
			return nil, fmt.Errorf("CapSolver 解 Cloudflare Challenge 失败: %s (%s)", resp.ErrorDescription, resp.ErrorCode)
		}

		// idle / processing：继续轮询
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(capSolverPollInterval):
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("CapSolver 解 Cloudflare Challenge 超时（%s）", capSolverPollTimeout)
		}
	}
}

var capSolverHTTPClient = &http.Client{Timeout: 30 * time.Second}

func capSolverPost(ctx context.Context, path string, payload any) (*capSolverResponse, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("序列化 CapSolver 请求失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, capSolverHost+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("构造 CapSolver 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := capSolverHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("CapSolver 请求失败: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取 CapSolver 响应失败: %w", err)
	}

	var out capSolverResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("解析 CapSolver 响应失败: %w", err)
	}
	return &out, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
