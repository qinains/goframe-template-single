package cron

import (
	"context"

	"goframe-template-single/api/cron/v1"
	"goframe-template-single/internal/service"
)

// CronUpdate 更新定时任务配置请求
func (c *ControllerV1) CronUpdate(ctx context.Context, req *v1.CronUpdateReq) (res *v1.CronUpdateRes, err error) {
	return service.CronManager().Update(ctx, req)
}
