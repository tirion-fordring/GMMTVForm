package session

import (
	"GMMTVForm/common"
	"GMMTVForm/model"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/wangluozhe/requests/url"
)

// checkLogin returns false, nil only for a definitively invalid session.
// Transport errors and unexpected responses leave the cached token intact.
func checkLogin(ctx context.Context, user *model.User) (bool, error) {
	headers := common.GetHeader("me")
	if headers == nil {
		return false, fmt.Errorf("[用户 %s] 读取登录状态请求头配置失败", user.Email)
	}
	ctx, cancel := context.WithTimeout(ctx, common.AuthRequestTimeout)
	defer cancel()
	setAuthToken(user.Session, user.AccessToken)
	req := url.NewRequest()
	req.Headers = requestHeaders(headers, user.Session)
	resp, err := doRequest(ctx, user.Session, http.MethodGet, "https://register.gmm-tv.com/api/member/v1/auth/me", req)
	if err != nil {
		return false, fmt.Errorf("[用户 %s] 登录状态查询失败: %w", user.Email, err)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return false, nil
	}
	if !isSuccess(resp) {
		return false, fmt.Errorf("[用户 %s] 登录状态查询返回 HTTP %d，保留原登录凭据: %s", user.Email, resp.StatusCode, truncateBody(resp.Content))
	}
	log.Printf("me请求返回结果：%v", string(resp.Content))
	identity, err := parseMeUser(resp.Content)
	if err != nil {
		return false, fmt.Errorf("[用户 %s] 登录状态响应异常，保留原登录凭据: %w", user.Email, err)
	}
	if !strings.EqualFold(identity.Email, user.Email) || (user.ID != 0 && user.ID != identity.ID) {
		return false, nil
	}
	user.ID = identity.ID
	user.IsLoggedIn = true
	return true, nil
}

// The frontend accepts a direct user object or data/user response wrappers.
func parseMeUser(body []byte) (LoginUser, error) {
	for range 4 {
		var result struct {
			OK       *bool           `json:"ok"`
			Data     json.RawMessage `json:"data"`
			User     json.RawMessage `json:"user"`
			ID       json.Number     `json:"id"`
			UserID   json.Number     `json:"userId"`
			Email    string          `json:"email"`
			Username string          `json:"username"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return LoginUser{}, fmt.Errorf("用户资料不是预期的 JSON: %w", err)
		}
		if result.OK != nil && !*result.OK {
			return LoginUser{}, fmt.Errorf("接口返回 ok=false，未确认具体鉴权失败原因")
		}
		if len(result.Data) != 0 && string(result.Data) != "null" {
			body = result.Data
			continue
		}
		if len(result.User) != 0 && string(result.User) != "null" {
			body = result.User
			continue
		}
		if result.ID == "" {
			result.ID = result.UserID
		}
		id, err := result.ID.Int64()
		if err != nil || id <= 0 || strings.TrimSpace(result.Email) == "" {
			return LoginUser{}, fmt.Errorf("响应缺少有效用户 ID 或邮箱")
		}
		return LoginUser{ID: id, Email: strings.TrimSpace(result.Email), Username: result.Username}, nil
	}
	return LoginUser{}, fmt.Errorf("用户资料响应嵌套层级异常")
}
