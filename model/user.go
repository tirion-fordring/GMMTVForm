package model

import azuretls "github.com/Noooste/azuretls-client"

type User struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	AccessToken string `json:"-"`
	Session     *azuretls.Session
	IsLoggedIn  bool
}

type UsersInfo struct {
	Users    []*User          `json:"users"`
	UsersMap map[string]*User `json:"users_map"`
}
