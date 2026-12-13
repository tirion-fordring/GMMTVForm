package captcha_test

import (
	"GMMTVForm/captcha"
	"GMMTVForm/session"
	"context"
	"os"
	"os/signal"
	"syscall"
	"testing"
)

func TestSolveCFClearance(t *testing.T) {
	ctx, _ := signal.NotifyContext(
		context.Background(),
		os.Interrupt,    // Ctrl+C
		syscall.SIGTERM, // 普通 kill
	)
	// 初始化用户和本地保存的cookies
	users := session.InitUsers()
	// 主流程
	err := captcha.SolveCFClearance(ctx, users)
	if err != nil {
		t.Fatal(err)
	}
}
