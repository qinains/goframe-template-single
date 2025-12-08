package cron

import (
	"context"

	"goframe-template-single/api/cron/v1"
	"goframe-template-single/internal/service"
)

// CronDetail 获取定时任务详情请求
func (c *ControllerV1) CronDetail(ctx context.Context, req *v1.CronDetailReq) (res *v1.CronDetailRes, err error) {
	return service.CronManager().Detail(ctx, req)
}
