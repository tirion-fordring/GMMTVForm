package session

import (
	"GMMTVForm/common"
	"GMMTVForm/model"
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/wangluozhe/requests/url"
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
		req := url.NewRequest()
		req.Headers = requestHeaders(headers, user.Session)
		resp, err := doRequest(ctx, user.Session, http.MethodGet, "https://myip.ipip.net/json", req)
		if err != nil {
			return err
		}
		log.Printf("[用户 %s] 代理信息如下：%s", user.Email, string(resp.Content))
	}
	return nil
}
