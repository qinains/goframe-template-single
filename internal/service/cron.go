// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "goframe-template-single/api/cron/v1"
)

type (
	ICron interface {
		Start(ctx context.Context)
		Stop(ctx context.Context)
	}
	ICronManager interface {
		// List 获取定时任务列表
		List(ctx context.Context, in *v1.CronListReq) (*v1.CronListRes, error)
		// Detail 获取定时任务详情
		Detail(ctx context.Context, in *v1.CronDetailReq) (*v1.CronDetailRes, error)
		// Execute 手动执行定时任务
		Execute(ctx context.Context, in *v1.CronExecuteReq) (*v1.CronExecuteRes, error)
		// Toggle 启用/禁用定时任务
		Toggle(ctx context.Context, in *v1.CronToggleReq) (*v1.CronToggleRes, error)
		// Update 更新定时任务配置
		Update(ctx context.Context, in *v1.CronUpdateReq) (*v1.CronUpdateRes, error)
		// Logs 获取任务执行日志
		Logs(ctx context.Context, in *v1.CronLogsReq) (*v1.CronLogsRes, error)
		// Stats 获取任务统计信息
		Stats(ctx context.Context, in *v1.CronStatsReq) (*v1.CronStatsRes, error)
	}
)

var (
	localCron        ICron
	localCronManager ICronManager
)

func Cron() ICron {
	if localCron == nil {
		panic("implement not found for interface ICron, forgot register?")
	}
	return localCron
}

func RegisterCron(i ICron) {
	localCron = i
}

func CronManager() ICronManager {
	if localCronManager == nil {
		panic("implement not found for interface ICronManager, forgot register?")
	}
	return localCronManager
}

func RegisterCronManager(i ICronManager) {
	localCronManager = i
}
