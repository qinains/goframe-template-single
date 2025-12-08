package cron

import (
	"context"

	"goframe-template-single/api/cron/v1"
	"goframe-template-single/internal/service"
)

// CronToggle 启用/禁用定时任务请求
func (c *ControllerV1) CronToggle(ctx context.Context, req *v1.CronToggleReq) (res *v1.CronToggleRes, err error) {
	return service.CronManager().Toggle(ctx, req)
}
