package session

import (
	"GMMTVForm/common"
	"GMMTVForm/model"
	"context"
	"fmt"
	"log"
	"net/http"
)

func CheckCFClearance(ctx context.Context, usersInfo *model.UsersInfo) error {
	headers := common.GetHeader("event")
	if headers == nil {
		return fmt.Errorf("[用户 all] 读取event请求头配置失败")
	}
	ctx, cancel := context.WithTimeout(ctx, common.AuthRequestTimeout)
	defer cancel()
	for _, user := range usersInfo.Users {
		resp, err := user.Session.Get(
			"https://register.gmm-tv.com/event",
			requestHeaders(headers, user.Session),
			ctx,
		)
		if err != nil {
			return fmt.Errorf("[用户 %s] event页面查询失败: %w", user.Email, err)
		}
		if resp.StatusCode == http.StatusUnauthorized {
			return nil
		}
		if !isSuccess(resp) {
			return fmt.Errorf("[用户 %s] cf_clearance状态查询返回 HTTP %d，保留原登录凭据", user.Email, resp.StatusCode)
		}
		log.Printf("[用户 %s] cf_clearance检查通过", user.Email)
	}

	return nil
}
