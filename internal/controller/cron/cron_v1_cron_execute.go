package cron

import (
	"context"

	"goframe-template-single/api/cron/v1"
	"goframe-template-single/internal/service"
)

// CronExecute 执行定时任务请求
func (c *ControllerV1) CronExecute(ctx context.Context, req *v1.CronExecuteReq) (res *v1.CronExecuteRes, err error) {
	return service.CronManager().Execute(ctx, req)
}
