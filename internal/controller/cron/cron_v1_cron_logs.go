package cron

import (
	"context"

	"goframe-template-single/api/cron/v1"
	"goframe-template-single/internal/service"
)

// CronLogs 获取任务执行日志请求
func (c *ControllerV1) CronLogs(ctx context.Context, req *v1.CronLogsReq) (res *v1.CronLogsRes, err error) {
	return service.CronManager().Logs(ctx, req)
}
