package session

import (
	"GMMTVForm/common"
	"GMMTVForm/model"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/wangluozhe/requests/models"
	requrl "github.com/wangluozhe/requests/url"
)

const (
	cfChallengeAttempts = 5
	cfChallengeTimeout  = 90 * time.Second
)

var (
	cfUPMDRe = regexp.MustCompile(`cUPMDTk\s*:\s*["']([^"']+)["']`)
	cfTKRe   = regexp.MustCompile(`__cf_chl_tk=([^&"']+)`)
	cfMDRe   = regexp.MustCompile(`\bmd\s*:\s*['"]([^'"]*)['"]`)
	cfMDRDRe = regexp.MustCompile(`\bmdrd\s*:\s*['"]([^'"]*)['"]`)
)

// parseCFChallenge extracts the token/md/mdrd values from a Cloudflare
// challenge HTML page.
func parseCFChallenge(html string) (token, md, mdrd string, ok bool) {
	up := cfUPMDRe.FindStringSubmatch(html)
	if len(up) < 2 {
		return "", "", "", false
	}
	tk := cfTKRe.FindStringSubmatch(up[1])
	if len(tk) < 2 {
		return "", "", "", false
	}
	m := cfMDRe.FindStringSubmatch(html)
	if len(m) < 2 {
		return "", "", "", false
	}
	r := cfMDRDRe.FindStringSubmatch(html)
	if len(r) < 2 {
		return "", "", "", false
	}
	return tk[1], m[1], r[1], true
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func fetchEvent(ctx context.Context, user *model.User) (*models.Response, error) {
	headers := common.GetHeader("event")
	if headers == nil {
		return nil, fmt.Errorf("读取event请求头配置失败")
	}
	req := requrl.NewRequest()
	req.Headers = requestHeaders(headers, user.Session)
	return doRequest(ctx, user.Session, http.MethodGet, "https://register.gmm-tv.com/event", req)
}

// solveCFChallenge answers the managed challenge by posting the md/mdrd fields
// derived from _cf_chl_opt, matching the browser's final challenge request.
func solveCFChallenge(ctx context.Context, user *model.User, html string) error {
	base := common.GetHeader("event")
	if base == nil {
		return fmt.Errorf("读取event请求头配置失败")
	}

	for attempt := 1; attempt <= cfChallengeAttempts; attempt++ {
		token, md, mdrd, ok := parseCFChallenge(html)
		if !ok {
			return fmt.Errorf("Cloudflare 挑战页面缺少 _cf_chl_opt 字段")
		}
		keyMD := sha256Hex("md/" + token)
		keyMDRD := sha256Hex("mdrd/" + token)
		form := url.Values{keyMD: {md}, keyMDRD: {mdrd}}.Encode()

		headers := make(map[string]string, len(base)+7)
		for k, v := range base {
			headers[k] = v
		}
		headers["content-type"] = "application/x-www-form-urlencoded"
		headers["origin"] = "https://register.gmm-tv.com"
		headers["referer"] = "https://register.gmm-tv.com/event?__cf_chl_tk=" + token
		headers["sec-fetch-site"] = "same-origin"
		headers["sec-fetch-mode"] = "navigate"
		headers["sec-fetch-dest"] = "document"
		headers["user-agent"] = common.UserAgent

		req := requrl.NewRequest()
		req.Headers = requestHeaders(headers, user.Session)
		req.Body = form
		resp, err := doRequest(ctx, user.Session, http.MethodPost, "https://register.gmm-tv.com/event", req)
		if err != nil {
			return fmt.Errorf("提交 Cloudflare 挑战失败: %w", err)
		}
		if isSuccess(resp) {
			log.Printf("[用户 %s] Cloudflare 挑战提交成功（第 %d 次）", user.Email, attempt)
			return nil
		}
		log.Printf("[用户 %s] Cloudflare 挑战提交返回 HTTP %d（第 %d 次）", user.Email, resp.StatusCode, attempt)
		if resp.StatusCode != http.StatusForbidden {
			return fmt.Errorf("Cloudflare 挑战提交返回 HTTP %d: %s", resp.StatusCode, truncateBody(resp.Content))
		}
		html = string(resp.Content)
	}
	return fmt.Errorf("Cloudflare 挑战提交 %d 次后仍失败", cfChallengeAttempts)
}

func isCFChallenge(resp *models.Response) bool {
	return resp.StatusCode == http.StatusForbidden && strings.Contains(string(resp.Content), "_cf_chl_opt")
}

// FetchCFChallenge GETs /event and returns the 403 challenge HTML, if any.
// The caller passes the same HTML to CapSolver and to SolveCFChallenge.
func FetchCFChallenge(ctx context.Context, user *model.User) (string, bool, error) {
	resp, err := fetchEvent(ctx, user)
	if err != nil {
		return "", false, err
	}
	if isCFChallenge(resp) {
		return string(resp.Content), true, nil
	}
	return "", false, nil
}

// SolveCFChallenge posts the md/mdrd fields derived from the given challenge
// HTML. It must be called right after the clearance has been installed.
func SolveCFChallenge(ctx context.Context, user *model.User, html string) error {
	return solveCFChallenge(ctx, user, html)
}
