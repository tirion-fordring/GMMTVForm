package model

import (
	"github.com/wangluozhe/requests"
	"go.nhat.io/cookiejar"
)

type User struct {
	ID                  int64                    `json:"id"`
	Username            string                   `json:"username"`
	Email               string                   `json:"email"`
	Password            string                   `json:"password"`
	AccessToken         string                   `json:"-"`
	Session             *requests.Session        `json:"-"`
	PersistentCookieJar *cookiejar.PersistentJar `json:"-"`
	IsLoggedIn          bool                     `json:"-"`
}

type UsersInfo struct {
	Users    []*User          `json:"users"`
	UsersMap map[string]*User `json:"users_map"`
}
