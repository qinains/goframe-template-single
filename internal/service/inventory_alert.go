// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"goframe-template-single/internal/model"
)

type (
	IInventoryAlert interface {
		// CreateInventoryAlert 创建库存预警
		CreateInventoryAlert(ctx context.Context, in *model.CreateInventoryAlertInput) (*model.CreateInventoryAlertOutput, error)
		// UpdateInventoryAlert 更新库存预警
		UpdateInventoryAlert(ctx context.Context, in *model.UpdateInventoryAlertInput) (*model.UpdateInventoryAlertOutput, error)
		// DeleteInventoryAlert 删除库存预警
		DeleteInventoryAlert(ctx context.Context, in *model.DeleteInventoryAlertInput) (*model.DeleteInventoryAlertOutput, error)
		// GetInventoryAlert 获取库存预警详情
		GetInventoryAlert(ctx context.Context, in *model.GetInventoryAlertInput) (*model.GetInventoryAlertOutput, error)
		// GetInventoryAlertList 获取库存预警列表
		GetInventoryAlertList(ctx context.Context, in *model.GetInventoryAlertListInput) (*model.GetInventoryAlertListOutput, error)
		// TriggerInventoryAlert 触发库存预警
		TriggerInventoryAlert(ctx context.Context, in *model.TriggerInventoryAlertInput) (*model.TriggerInventoryAlertOutput, error)
		// ProcessInventoryAlert 处理库存预警
		ProcessInventoryAlert(ctx context.Context, in *model.ProcessInventoryAlertInput) (*model.ProcessInventoryAlertOutput, error)
		// BatchProcessInventoryAlerts 批量处理库存预警
		BatchProcessInventoryAlerts(ctx context.Context, in *model.BatchProcessInventoryAlertsInput) (*model.BatchProcessInventoryAlertsOutput, error)
		// CheckStockLevels 检查库存水平
		CheckStockLevels(ctx context.Context, in *model.CheckStockLevelsInput) (*model.CheckStockLevelsOutput, error)
		// GetInventoryOverview 获取库存概览
		GetInventoryOverview(ctx context.Context, in *model.GetInventoryOverviewInput) (*model.GetInventoryOverviewOutput, error)
		// GetInventoryStatistics 获取库存统计
		GetInventoryStatistics(ctx context.Context, in *model.GetInventoryStatisticsInput) (*model.GetInventoryStatisticsOutput, error)
		// GetInventoryMetrics 获取库存指标
		GetInventoryMetrics(ctx context.Context, in *model.GetInventoryMetricsInput) (*model.GetInventoryMetricsOutput, error)
		// GetStockMovementHistory 获取库存变动历史
		GetStockMovementHistory(ctx context.Context, in *model.GetStockMovementHistoryInput) (*model.GetStockMovementHistoryOutput, error)
	}
)

var (
	localInventoryAlert IInventoryAlert
)

func InventoryAlert() IInventoryAlert {
	if localInventoryAlert == nil {
		panic("implement not found for interface IInventoryAlert, forgot register?")
	}
	return localInventoryAlert
}

func RegisterInventoryAlert(i IInventoryAlert) {
	localInventoryAlert = i
}
