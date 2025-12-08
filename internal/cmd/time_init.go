package cmd

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"goframe-template-single/internal/pkg/timeutil"
)

// initTimeUtil 初始化时间工具
func initTimeUtil(ctx context.Context) error {
	if err := timeutil.InitTimeConfig(); err != nil {
		return err
	}

	// 设置当前时间为测试时钟（可选，开发环境使用）
	if g.Cfg().MustGet(ctx, "logger.level").String() == "all" {
		// 开发环境下可以使用模拟时钟
		testTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
		mockClock := timeutil.NewMockClock(testTime)
		timeutil.SetClock(mockClock)
	}

	return nil
}