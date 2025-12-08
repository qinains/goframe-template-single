package cron

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"

	"goframe-template-single/internal/service"
)

type sCron struct{}

func init() {
	service.RegisterCron(New())
}

func New() *sCron {
	return &sCron{}
}

func (s *sCron) Start(ctx context.Context) {
	if !g.Cfg().MustGet(ctx, "cron.enabled", false).Bool() {
		g.Log().Info(ctx, "定时任务已禁用，跳过启动")
		return
	}

	g.Log().Info(ctx, "启动定时任务服务...")

	// 示例定时任务 - 每小时执行（秒 分 时 日 月 周）
	if _, err := gcron.AddSingleton(ctx, g.Cfg().MustGet(ctx, "cron.coupon.expire", "# 0 * * * *").String(), func(ctx context.Context) {
		// if err := service.Coupon().ExpireCoupons(ctx); err != nil {
		// 	g.Log().Errorf(ctx, "处理过期优惠券失败: %v", err)
		// }
	}); err != nil {
		g.Log().Errorf(ctx, "注册过期处理定时任务失败: %v", err)
	}

	g.Log().Info(ctx, "定时任务服务启动完成")
}

func (s *sCron) Stop(ctx context.Context) {
	g.Log().Info(ctx, "停止定时任务服务...")
	gcron.Stop()
	g.Log().Info(ctx, "定时任务服务已停止")
}
