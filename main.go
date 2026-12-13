package main

import (
	"GMMTVForm/process"
	"GMMTVForm/session"
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,    // Ctrl+C
		syscall.SIGTERM, // 普通 kill
	)
	// 初始化用户和本地保存的cookies
	users := session.InitUsers()
	// 主流程
	err := process.Run(ctx, users)
	stop()
	if err != nil {
		log.Printf("程序结束: %v", err)
		if errors.Is(err, context.Canceled) {
			os.Exit(130)
		}
		os.Exit(1)
	}
}
