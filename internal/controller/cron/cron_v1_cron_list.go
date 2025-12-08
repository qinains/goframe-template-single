package cron

import (
	"context"

	"goframe-template-single/api/cron/v1"
	"goframe-template-single/internal/service"
)

// CronList 定时任务列表请求
func (c *ControllerV1) CronList(ctx context.Context, req *v1.CronListReq) (res *v1.CronListRes, err error) {
	return service.CronManager().List(ctx, req)
}
