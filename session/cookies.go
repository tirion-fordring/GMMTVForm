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

	chttp "github.com/wangluozhe/chttp"
	chttpcookiejar "github.com/wangluozhe/chttp/cookiejar"
	persistjar "go.nhat.io/cookiejar"
	"golang.org/x/net/publicsuffix"
)

const cookieHost = "register.gmm-tv.com"

// initCookieJar loads this account's cookies before its first request.
func initCookieJar(user *model.User) error {
	if user == nil || user.Session == nil {
		return fmt.Errorf("用户 Session 未初始化")
	}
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
	var entries map[string]map[string]persistjar.Entry
	if err == nil {
		if err := json.Unmarshal(data, &entries); err != nil {
			return fmt.Errorf("解析 Cookie 文件失败: %w", err)
		}
	}

	persistent := persistjar.NewPersistentJar(
		persistjar.WithFilePath(filename),
		persistjar.WithFilePerm(0600),
		persistjar.WithPublicSuffixList(publicsuffix.List),
	)
	// Loading is lazy. Force it before any possible exit-time Sync(), including
	// when cancellation happens before this account makes its first request.
	persistent.Cookies(&url.URL{Scheme: "https", Host: "cookie-init.invalid"})

	jar, err := chttpcookiejar.New(&chttpcookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		return fmt.Errorf("创建 CookieJar 失败: %w", err)
	}
	// Seed the session jar with the persisted cookies. The entries are read
	// directly from the snapshot because the jar's Cookies method only returns
	// name/value and would lose Domain/Path/Secure.
	seedCookieJar(jar, entries)

	user.Session.Cookies = jar
	user.PersistentCookieJar = persistent
	return nil
}

// SaveAllCookies saves every account, collecting errors without stopping early.
func SaveAllCookies(usersInfo *model.UsersInfo) error {
	if usersInfo == nil {
		return nil
	}
	var saveErrors []error
	for _, user := range usersInfo.Users {
		if user == nil || user.Session == nil || user.Session.Cookies == nil {
			continue
		}
		if user.PersistentCookieJar == nil {
			saveErrors = append(saveErrors, fmt.Errorf("[用户 %s] 未配置持久化 CookieJar", user.Email))
			continue
		}

		syncCookiesToPersistent(user)
		if err := user.PersistentCookieJar.Sync(); err != nil {
			saveErrors = append(saveErrors, fmt.Errorf("[用户 %s] 保存 Cookie 失败: %w", user.Email, err))
			continue
		}

		log.Printf("[用户 %s] Cookie 已保存", user.Email)
	}
	return errors.Join(saveErrors...)
}

func seedCookieJar(jar *chttpcookiejar.Jar, entries map[string]map[string]persistjar.Entry) {
	for _, bucket := range entries {
		for _, entry := range bucket {
			host := strings.TrimPrefix(entry.Domain, ".")
			if host == "" {
				continue
			}
			path := entry.Path
			if path == "" {
				path = "/"
			}
			domain := entry.Domain
			if entry.HostOnly {
				domain = ""
			}
			u := &url.URL{Scheme: "https", Host: host, Path: path}
			jar.SetCookies(u, []*chttp.Cookie{{
				Name:     entry.Name,
				Value:    entry.Value,
				Quoted:   entry.Quoted,
				Domain:   domain,
				Path:     entry.Path,
				Expires:  entry.Expires,
				Secure:   entry.Secure,
				HttpOnly: entry.HttpOnly,
				SameSite: parseSameSite(entry.SameSite),
			}})
		}
	}
}

func parseSameSite(value string) chttp.SameSite {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "lax":
		return chttp.SameSiteLaxMode
	case "strict":
		return chttp.SameSiteStrictMode
	case "none":
		return chttp.SameSiteNoneMode
	default:
		return chttp.SameSiteDefaultMode
	}
}

// syncCookiesToPersistent saves the root-path cookies. Cookies returns only
// name/value, so querying deeper paths would re-add the same cookies under
// those paths and send duplicates on the next run.
func syncCookiesToPersistent(user *model.User) {
	u := &url.URL{Scheme: "https", Host: cookieHost, Path: "/"}
	cookies := user.Session.Cookies.Cookies(u)
	if len(cookies) == 0 {
		return
	}
	std := common.ToStdCookies(cookies)
	for _, c := range std {
		c.Path = "/"
		c.Domain = ""
		c.Raw = ""
		c.RawExpires = ""
	}
	user.PersistentCookieJar.SetCookies(u, std)
}
