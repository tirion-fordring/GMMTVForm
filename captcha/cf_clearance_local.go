package captcha

import (
	"GMMTVForm/model"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"GMMTVForm/common"
)

const (
	localFetchURL     = "http://127.0.0.1:6666/fetch"
	localFetchTimeout = 3 * time.Minute
)

var localFetchClient = &http.Client{Timeout: localFetchTimeout}

type LocalFetchResult struct {
	Response struct {
		URL          string            `json:"url"`
		Status       int               `json:"status"`
		Reason       string            `json:"reason"`
		Headers      map[string]string `json:"headers"`
		Body         string            `json:"body"`
		BodyEncoding string            `json:"body_encoding"`
	} `json:"response"`
	Cookies []ScraplingCookie `json:"cookies"`
}

// ScraplingCookie 对应本地 Scrapling 服务返回的 cookie 结构（字段名与 OpenAPI 一致）。
type ScraplingCookie struct {
	Name     string   `json:"name"`
	Value    string   `json:"value"`
	Domain   *string  `json:"domain"`
	Path     *string  `json:"path"`
	Expires  *float64 `json:"expires"` // Unix 秒，可带小数
	HTTPOnly *bool    `json:"httpOnly"`
	Secure   *bool    `json:"secure"`
	SameSite *string  `json:"sameSite"`
}

// ToHTTPCookie 把 Scrapling 的 cookie 转成标准 http.Cookie，方便写进 CookieJar。
func (c ScraplingCookie) ToHTTPCookie() *http.Cookie {
	hc := &http.Cookie{Name: c.Name, Value: c.Value}
	if c.Domain != nil {
		hc.Domain = *c.Domain
	}
	if c.Path != nil {
		hc.Path = *c.Path
	}
	if c.Expires != nil && *c.Expires > 0 {
		sec := int64(*c.Expires)
		hc.Expires = time.Unix(sec, int64((*c.Expires-float64(sec))*1e9))
	}
	if c.HTTPOnly != nil {
		hc.HttpOnly = *c.HTTPOnly
	}
	if c.Secure != nil {
		hc.Secure = *c.Secure
	}
	if c.SameSite != nil {
		switch *c.SameSite {
		case "None":
			hc.SameSite = http.SameSiteNoneMode
		case "Lax":
			hc.SameSite = http.SameSiteLaxMode
		case "Strict":
			hc.SameSite = http.SameSiteStrictMode
		}
	}
	return hc
}

// FetchLocal fetches a page through the local Scrapling service.
// The cookies parameter is reserved and is not sent yet.
func FetchLocal(ctx context.Context, targetURL, proxy string, cookies map[string]string) (*LocalFetchResult, error) {
	headers := common.GetHeader("event")
	if headers == nil {
		return nil, fmt.Errorf("读取 event 请求头配置失败")
	}
	// Never forward cookies from the shared event header configuration.
	for name := range headers {
		if strings.EqualFold(name, "cookie") {
			delete(headers, name)
		}
	}
	headers["user-agent"] = common.UserAgent

	body, err := json.Marshal(map[string]any{
		"url":     targetURL,
		"headers": headers,
		"proxy":   proxy,
	})
	if err != nil {
		return nil, fmt.Errorf("序列化 Scrapling 请求失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, localFetchURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("构造 Scrapling 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := localFetchClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求本地 Scrapling 服务失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		detail, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
		if err != nil {
			return nil, fmt.Errorf("读取 Scrapling 错误响应失败 (HTTP %d): %w", resp.StatusCode, err)
		}
		return nil, fmt.Errorf("Scrapling 服务返回 HTTP %d: %s", resp.StatusCode, detail)
	}

	var result LocalFetchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析 Scrapling 响应失败: %w", err)
	}
	if result.Response.Status == 0 {
		return nil, fmt.Errorf("Scrapling 响应缺少目标状态码")
	}
	return &result, nil
}

func SolveCFClearanceLocal(ctx context.Context, usersInfo *model.UsersInfo) error {
	if usersInfo == nil {
		return fmt.Errorf("users info is nil")
	}

	// 写进每个用户的 CookieJar（而非 Session.Cookies），才会做域名匹配并被持久化。
	u := &url.URL{Scheme: "https", Host: "register.gmm-tv.com"}
	var wg sync.WaitGroup
	for i, user := range usersInfo.Users {
		if user == nil || user.Session == nil {
			continue
		}
		proxy := ""
		if common.IsProxy {
			proxy = common.ProxyHttps[i]
			proxy = strings.ReplaceAll(proxy, "socks5", "http")
		}
		wg.Go(func() {
			// cf_clearance 与用户无关，拉一次即可，所有用户共用。
			local, err := FetchLocal(ctx, "https://register.gmm-tv.com/event", proxy, nil)
			if err != nil {
				log.Printf("[用户 %v] scrapling请求出错：%v", user.Email, err)
				return
			}

			var clearance *http.Cookie
			for _, c := range local.Cookies {
				if c.Name == "cf_clearance" {
					clearance = c.ToHTTPCookie()
					break
				}
			}
			if clearance == nil {
				log.Printf("[用户 %v] scrapling 响应里没有 cf_clearance", user.Email)
				return
			}
			if jar := user.Session.CookieJar; jar != nil {
				common.SetCookies(jar, u, []*http.Cookie{clearance})
			}
		})
	}
	wg.Wait()
	return nil
}
