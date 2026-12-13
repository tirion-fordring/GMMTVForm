package session

import (
	"GMMTVForm/common"
	"GMMTVForm/model"
	"context"
	"fmt"
	"log"
)

func CheckProxy(ctx context.Context, usersInfo *model.UsersInfo) error {
	if !common.IsProxy {
		return nil
	}
	if usersInfo == nil {
		return fmt.Errorf("users info is nil")
	}
	headers := common.GetHeader("ipinfo")
	for _, user := range usersInfo.Users {
		//resp, err := user.Session.Get("https://api.ipify.org?format=json", ctx)
		resp, err := user.Session.Get("https://myip.ipip.net/json", ctx, requestHeaders(headers, user.Session))
		if err != nil {
			return err
		}
		log.Printf("[用户 %s] 代理信息如下：%s", user.Email, string(resp.Body))
	}
	return nil
}
