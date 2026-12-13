package session

import (
	"GMMTVForm/common"
	"GMMTVForm/model"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wangluozhe/requests/url"
)

type LoginParams struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	OK          bool      `json:"ok"`
	AccessToken string    `json:"access_token"`
	User        LoginUser `json:"user"`
}

type LoginUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func InitUsers() *model.UsersInfo {
	users := &model.UsersInfo{
		UsersMap: make(map[string]*model.User),
	}
	profile := loadTLSProfile()
	dir := filepath.Join("config", "users")
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Printf("读取目录 %s 失败: %v", dir, err)
		return nil
	}

	for i, entry := range entries {
		if i == 1 {
			break
		}
		// 只读取普通文件，遇到目录、符号链接等就跳过
		if !entry.Type().IsRegular() {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			log.Printf("读取文件 %s 失败: %v", path, err)
			return nil
		}
		userData := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
		if len(userData) < 3 || strings.TrimSpace(userData[1]) == "" {
			log.Printf("用户文件 %s 格式错误：需要用户名、邮箱和密码三行", path)
			return nil
		}
		user := &model.User{
			Username: strings.TrimSpace(userData[0]),
			Email:    strings.TrimSpace(userData[1]),
			Password: userData[2],
			Session:  newHTTPSession(),
		}
		applyFingerprint(user.Session, profile)
		if common.IsProxy {
			user.Session.Proxies = common.ProxyHttps[i]
		}
		if err := initCookieJar(user); err != nil {
			log.Printf("[用户 %s] 初始化 CookieJar 失败: %v", user.Email, err)
			return nil
		}
		if err := loadAuth(user); err != nil {
			log.Printf("[用户 %s] 初始化登录凭据失败: %v", user.Email, err)
			return nil
		}
		users.Users = append(users.Users, user)
		users.UsersMap[user.Email] = user
		log.Printf("已读取用户：%s，email: %s", userData[0], userData[1])
	}
	return users
}

// Login reuses sessions confirmed by /me and logs in only when needed.
func Login(ctx context.Context, usersInfo *model.UsersInfo) error {
	if usersInfo == nil {
		return fmt.Errorf("用户信息未初始化")
	}
	for _, user := range usersInfo.Users {
		if err := ctx.Err(); err != nil {
			return err
		}
		if user == nil || user.Session == nil {
			return fmt.Errorf("用户 Session 未初始化")
		}
		user.IsLoggedIn = false
		if user.AccessToken != "" {
			valid, err := checkLogin(ctx, user)
			if err != nil {
				return err
			}
			if valid {
				log.Printf("[用户 %s] 已确认登录有效，跳过登录", user.Email)
				continue
			}
			log.Printf("[用户 %s] 登录凭据已失效或账号不匹配，重新登录", user.Email)
			user.AccessToken = ""
			user.ID = 0
			setAuthToken(user.Session, "")
			if err := saveAuth(user); err != nil {
				return fmt.Errorf("[用户 %s] %w", user.Email, err)
			}
		}
		if err := loginUser(ctx, user); err != nil {
			return err
		}
	}
	return nil
}

func loginUser(ctx context.Context, user *model.User) error {
	headers := common.GetHeader("login")
	if headers == nil {
		return fmt.Errorf("[用户 %s] 读取登录请求头配置失败", user.Email)
	}
	ctx, cancel := context.WithTimeout(ctx, common.AuthRequestTimeout)
	defer cancel()
	var result LoginResponse
	req := url.NewRequest()
	req.Json = map[string]string{
		"email": user.Email, "password": user.Password, "username": user.Username,
	}
	req.Headers = requestHeaders(headers, user.Session)
	resp, err := doRequest(ctx, user.Session, http.MethodPost, "https://register.gmm-tv.com/api/member/v1/auth/login", req)
	if err != nil {
		return fmt.Errorf("[用户 %s] 登录请求失败: %w", user.Email, err)
	}
	if !isSuccess(resp) {
		return fmt.Errorf("[用户 %s] 登录接口返回 HTTP %d", user.Email, resp.StatusCode)
	}
	_ = resp.Json(&result)
	if !result.OK || result.AccessToken == "" {
		return fmt.Errorf("[用户 %s] 登录未成功或响应缺少 access_token", user.Email)
	}
	if result.User.ID <= 0 || !strings.EqualFold(result.User.Email, user.Email) {
		return fmt.Errorf("[用户 %s] 登录响应中的账号资料不匹配", user.Email)
	}
	user.ID = result.User.ID
	user.AccessToken = result.AccessToken
	setAuthToken(user.Session, result.AccessToken)
	user.IsLoggedIn = true
	if err := saveAuth(user); err != nil {
		return fmt.Errorf("[用户 %s] 登录成功，但保存凭据失败: %w", user.Email, err)
	}
	log.Printf("[用户 %s] 登录成功，user.id: %d", user.Email, user.ID)
	return nil
}
