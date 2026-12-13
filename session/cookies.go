package session

import (
	"GMMTVForm/common"
	"GMMTVForm/model"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"go.nhat.io/cookiejar"
	"golang.org/x/net/publicsuffix"
)

// initCookieJar loads this account's cookies before its first request.
func initCookieJar(user *model.User) error {
	if user.Email == "" || strings.ContainsAny(user.Email, "/\\\x00") {
		return fmt.Errorf("邮箱包含无效文件名字符")
	}
	if err := os.MkdirAll("cookies", 0700); err != nil {
		return fmt.Errorf("创建 Cookie 目录失败: %w", err)
	}
	filename := filepath.Join("config/cookies", user.Email+".json")

	// Validate the file explicitly: the library otherwise logs load errors and
	// starts with an empty jar, which could overwrite an unreadable snapshot.
	data, err := os.ReadFile(filename)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("读取 Cookie 文件失败: %w", err)
	}
	if err == nil {
		var snapshot map[string]map[string]cookiejar.Entry
		if err := json.Unmarshal(data, &snapshot); err != nil {
			return fmt.Errorf("解析 Cookie 文件失败: %w", err)
		}
	}

	jar := cookiejar.NewPersistentJar(
		cookiejar.WithFilePath(filename),
		cookiejar.WithFilePerm(0600),
		cookiejar.WithPublicSuffixList(publicsuffix.List),
	)
	// Loading is lazy. Force it before any possible exit-time Sync(), including
	// when cancellation happens before this account makes its first request.
	jar.Cookies(&url.URL{Scheme: "https", Host: "cookie-init.invalid"})
	user.Session.CookieJar = common.NewFHTTPCookieJar(jar)
	return nil
}

// SaveAllCookies saves every account, collecting errors without stopping early.
func SaveAllCookies(usersInfo *model.UsersInfo) error {
	if usersInfo == nil {
		return nil
	}
	var saveErrors []error
	for _, user := range usersInfo.Users {
		if user == nil || user.Session == nil {
			continue
		}

		jar, ok := user.Session.CookieJar.(interface {
			Sync() error
		})
		if !ok {
			saveErrors = append(saveErrors, fmt.Errorf("[用户 %s] 未配置持久化 CookieJar", user.Email))
			continue
		}

		if err := jar.Sync(); err != nil {
			saveErrors = append(saveErrors, fmt.Errorf("[用户 %s] 保存 Cookie 失败: %w", user.Email, err))
			continue
		}

		log.Printf("[用户 %s] Cookie 已保存", user.Email)
	}
	return errors.Join(saveErrors...)
}
