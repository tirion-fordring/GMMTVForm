package common

import (
	"fmt"
	"runtime"
	"time"
)

type ScheduleTime struct {
	Year        int `json:"year"`
	Month       int `json:"month"`
	Day         int `json:"day"`
	Hour        int `json:"hour"`
	Minute      int `json:"minute"`
	Second      int `json:"second,omitempty"`
	Millisecond int `json:"millisecond,omitempty"`
}

// ScheduleAtSpecificMicrosecond 使用 runtime.Gosched 轮询方式，在指定毫秒时间点执行任务
func ScheduleAtSpecificMicrosecond(startTime ScheduleTime) {
	fmt.Printf("[INFO] Waiting until %d-%d-%d %d:%d:%d::%d ...\n", startTime.Year, startTime.Month, startTime.Day, startTime.Hour, startTime.Minute, startTime.Second, startTime.Millisecond)
	loc, _ := time.LoadLocation("Asia/Shanghai")

	// 构造目标时间（包含毫秒）
	target := time.Date(startTime.Year, time.Month(startTime.Month), startTime.Day, startTime.Hour, startTime.Minute, startTime.Second, startTime.Millisecond*1e6, loc)

	for {
		nowN := time.Now().In(loc)
		diff := target.Sub(nowN)

		if diff <= 0 {
			break // 达到或超过目标时间
		} else if diff > 100*time.Millisecond {
			// 距离目标时间较远，使用普通sleep
			time.Sleep(50 * time.Millisecond)
		} else if diff > 10*time.Millisecond {
			// 距离目标时间较近，减少sleep时间
			time.Sleep(5 * time.Millisecond)
		} else {
			// 非常接近目标时间，使用轮询
			runtime.Gosched()
		}
	}

	// 执行任务
	//taskFunc()
}
