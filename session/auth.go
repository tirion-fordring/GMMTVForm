package session

import (
	"GMMTVForm/model"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type savedAuth struct {
	Email       string `json:"email"`
	UserID      int64  `json:"user_id"`
	AccessToken string `json:"access_token"`
}

func authFilename(email string) (string, error) {
	if email == "" || strings.ContainsAny(email, "/\\\x00") {
		return "", fmt.Errorf("邮箱包含无效文件名字符")
	}
	return filepath.Join("tokens", email+".json"), nil
}

func loadAuth(user *model.User) error {
	filename, err := authFilename(user.Email)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("读取登录凭据失败: %w", err)
	}
	var saved savedAuth
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("解析登录凭据失败: %w", err)
	}
	if !strings.EqualFold(saved.Email, user.Email) {
		return fmt.Errorf("登录凭据中的邮箱与当前账号不匹配")
	}
	user.ID = saved.UserID
	user.AccessToken = saved.AccessToken
	setAuthToken(user.Session, user.AccessToken)
	// Cached credentials alone are not proof of a live server-side session.
	user.IsLoggedIn = false
	return nil
}

func saveAuth(user *model.User) error {
	filename, err := authFilename(user.Email)
	if err != nil {
		return err
	}
	if user.AccessToken == "" {
		if err := os.Remove(filename); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("清除失效登录凭据失败: %w", err)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
		return fmt.Errorf("创建登录凭据目录失败: %w", err)
	}
	// Replace the snapshot only after the complete new token has been written.
	file, err := os.CreateTemp(filepath.Dir(filename), ".token-*.tmp")
	if err != nil {
		return fmt.Errorf("创建登录凭据临时文件失败: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := json.NewEncoder(file).Encode(savedAuth{
		Email: user.Email, UserID: user.ID, AccessToken: user.AccessToken,
	}); err != nil {
		return fmt.Errorf("保存登录凭据失败: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("写入登录凭据失败: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("关闭登录凭据文件失败: %w", err)
	}
	if err := os.Rename(file.Name(), filename); err != nil {
		return fmt.Errorf("更新登录凭据文件失败: %w", err)
	}
	return nil
}

// SaveAllSessions persists cookies and tokens, even when one account fails.
func SaveAllSessions(usersInfo *model.UsersInfo) error {
	errs := []error{SaveAllCookies(usersInfo)}
	if usersInfo != nil {
		for _, user := range usersInfo.Users {
			if user == nil || user.Session == nil {
				continue
			}
			if err := saveAuth(user); err != nil {
				errs = append(errs, fmt.Errorf("[用户 %s] %w", user.Email, err))
			}
		}
	}
	return errors.Join(errs...)
}
