package process

import (
	"GMMTVForm/captcha"
	"GMMTVForm/common"
	"GMMTVForm/model"
	"GMMTVForm/session"
	"context"
	"errors"
	"fmt"
	"time"
)

func Run(ctx context.Context, users *model.UsersInfo) (err error) {
	defer func() {
		err = errors.Join(err, session.SaveAllSessions(users))
	}()
	if users == nil {
		return fmt.Errorf("用户初始化失败，请检查 config/users、cookies 和 tokens 目录")
	}
	// 检查代理是否可用，不可用则更换
	err = session.CheckProxy(ctx, users)
	if err != nil {
		return err
	}
	// 通过 CapSolver 解出 cf_clearance
	if err := captcha.SolveCFClearance(ctx, users); err != nil {
		return err
	}

	time.Sleep(2 * time.Second)
	// 提交 Cloudflare 的 md/mdrd 挑战，进入 event 页面验证
	if err := session.CheckCFClearance(ctx, users); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)

	// 如果cookies失效则登录
	if err := session.Login(ctx, users); err != nil {
		return err
	}
	// 验证完成，计算token
	token, err := captcha.SolveTurnstile(ctx, common.SiteKey, common.FormPageURL)
	if err != nil {
		return err
	}
	common.ScheduleAtSpecificMicrosecond(common.ScheduleTime{
		Year:   2026,
		Month:  12,
		Day:    14,
		Hour:   13,
		Minute: 0,
		Second: 0,
	})
	// 获取完token，发送请求
	return session.SendForm(ctx, users, token)
}
