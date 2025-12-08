// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package cron

import (
	"context"

	"goframe-template-single/api/cron/v1"
)

type ICronV1 interface {
	CronList(ctx context.Context, req *v1.CronListReq) (res *v1.CronListRes, err error)
	CronDetail(ctx context.Context, req *v1.CronDetailReq) (res *v1.CronDetailRes, err error)
	CronExecute(ctx context.Context, req *v1.CronExecuteReq) (res *v1.CronExecuteRes, err error)
	CronToggle(ctx context.Context, req *v1.CronToggleReq) (res *v1.CronToggleRes, err error)
	CronUpdate(ctx context.Context, req *v1.CronUpdateReq) (res *v1.CronUpdateRes, err error)
	CronLogs(ctx context.Context, req *v1.CronLogsReq) (res *v1.CronLogsRes, err error)
	CronStats(ctx context.Context, req *v1.CronStatsReq) (res *v1.CronStatsRes, err error)
}
