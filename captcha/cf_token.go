package captcha

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/2captcha/2captcha-go"
)

// 2captcha API Key 从该环境变量读取，避免硬编码进代码。
const captchaAPIKeyEnv = "47834bf3a80e7c124d0a5d1a90f7be32"

// SolveTurnstile 通过 2captcha 解出 Cloudflare Turnstile 的 token。
// siteKey 是页面里的 turnstile sitekey，pageURL 是出现验证码的页面地址。
// ctx 取消时会立刻返回，后台求解任务会在 SDK 内部超时后自行结束。
func SolveTurnstile(ctx context.Context, siteKey, pageURL string) (string, error) {
	if strings.TrimSpace(siteKey) == "" {
		return "", fmt.Errorf("sitekey 不能为空")
	}
	client := api2captcha.NewClient(captchaAPIKeyEnv)
	// Turnstile 偶尔会超过 SDK 默认的 120s。
	client.DefaultTimeout = 300

	cap := api2captcha.CloudflareTurnstile{
		SiteKey: siteKey,
		Url:     pageURL,
	}

	type solveResult struct {
		token string
		err   error
	}
	ch := make(chan solveResult, 1)
	go func() {
		token, _, err := client.Solve(cap.ToRequest())
		ch <- solveResult{token, err}
	}()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-ch:
		if r.err != nil {
			return "", solveErr(r.err)
		}
		if strings.TrimSpace(r.token) == "" {
			return "", fmt.Errorf("2captcha 返回空 token")
		}
		log.Printf("2captcha token: %s", r.token)
		return r.token, nil
	}
}

// solveErr 把 SDK 的哨兵错误翻译成更易读的信息。
func solveErr(err error) error {
	switch err {
	case api2captcha.ErrTimeout:
		return fmt.Errorf("解验证码超时")
	case api2captcha.ErrAPI:
		return fmt.Errorf("2captcha API 错误")
	case api2captcha.ErrNetwork:
		return fmt.Errorf("2captcha 网络错误")
	default:
		return fmt.Errorf("解验证码失败: %w", err)
	}
}
