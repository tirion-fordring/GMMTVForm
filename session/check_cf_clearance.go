package session

import (
	"GMMTVForm/model"
	"context"
	"fmt"
	"log"
	"net/http"
)

// CheckCFClearance fetches /event for each user. When Cloudflare returns its
// managed challenge, it answers the md/mdrd challenge and retries.
func CheckCFClearance(ctx context.Context, usersInfo *model.UsersInfo) error {
	if usersInfo == nil {
		return fmt.Errorf("users info is nil")
	}
	for _, user := range usersInfo.Users {
		if user == nil || user.Session == nil {
			continue
		}
		reqCtx, cancel := context.WithTimeout(ctx, cfChallengeTimeout)
		resp, err := fetchEvent(reqCtx, user)
		if err != nil {
			cancel()
			return fmt.Errorf("[用户 %s] event页面查询失败: %w", user.Email, err)
		}
		if resp.StatusCode == http.StatusUnauthorized {
			cancel()
			return nil
		}
		if isCFChallenge(resp) {
			log.Printf("[用户 %s] 收到 Cloudflare 挑战，提交 md/mdrd 字段", user.Email)
			if err := solveCFChallenge(reqCtx, user, string(resp.Content)); err != nil {
				cancel()
				return fmt.Errorf("[用户 %s] %w", user.Email, err)
			}
			resp, err = fetchEvent(reqCtx, user)
			if err != nil {
				cancel()
				return fmt.Errorf("[用户 %s] event页面重试失败: %w", user.Email, err)
			}
		}
		if !isSuccess(resp) {
			cancel()
			return fmt.Errorf("[用户 %s] cf_clearance状态查询返回 HTTP %d，保留原登录凭据: %s", user.Email, resp.StatusCode, truncateBody(resp.Content))
		}
		cancel()
		log.Printf("[用户 %s] cf_clearance检查通过", user.Email)
	}
	return nil
}
