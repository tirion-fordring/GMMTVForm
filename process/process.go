package process

import (
	"GMMTVForm/captcha"
	"GMMTVForm/model"
	"GMMTVForm/session"
	"context"
	"errors"
	"fmt"
	"log"
)

func Run(ctx context.Context, users *model.UsersInfo) (err error) {
	defer func() {
		err = errors.Join(err, session.SaveAllSessions(users))
	}()
	if users == nil {
		return fmt.Errorf("用户初始化失败，请检查 config/users、cookies 和 tokens 目录")
	}
	// 如果cookies失效则登录
	if err := session.Login(ctx, users); err != nil {
		return err
	}
	// 先获取一波cf_clearance
	err = captcha.SolveCFClearanceLocal(ctx, users)
	if err != nil {
		return err
	}
	// 验证cf_clearance是否有效，进入event页面验证
	clearance, err := session.CheckCFClearance(ctx, users)
	if err != nil {
		return err
	}
	log.Printf("%v", clearance)

	return nil
}
