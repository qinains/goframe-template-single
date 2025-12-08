package cron

import (
	"context"

	"goframe-template-single/api/cron/v1"
	"goframe-template-single/internal/service"
)

// CronStats 获取任务统计信息请求
func (c *ControllerV1) CronStats(ctx context.Context, req *v1.CronStatsReq) (res *v1.CronStatsRes, err error) {
	return service.CronManager().Stats(ctx, req)
}
