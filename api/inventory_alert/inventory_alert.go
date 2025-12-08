// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
)

type IInventoryAlertV1 interface {
	CreateInventoryAlert(ctx context.Context, req *v1.CreateInventoryAlertReq) (res *v1.CreateInventoryAlertRes, err error)
	UpdateInventoryAlert(ctx context.Context, req *v1.UpdateInventoryAlertReq) (res *v1.UpdateInventoryAlertRes, err error)
	DeleteInventoryAlert(ctx context.Context, req *v1.DeleteInventoryAlertReq) (res *v1.DeleteInventoryAlertRes, err error)
	GetInventoryAlert(ctx context.Context, req *v1.GetInventoryAlertReq) (res *v1.GetInventoryAlertRes, err error)
	GetInventoryAlertList(ctx context.Context, req *v1.GetInventoryAlertListReq) (res *v1.GetInventoryAlertListRes, err error)
	TriggerInventoryAlert(ctx context.Context, req *v1.TriggerInventoryAlertReq) (res *v1.TriggerInventoryAlertRes, err error)
	ProcessInventoryAlert(ctx context.Context, req *v1.ProcessInventoryAlertReq) (res *v1.ProcessInventoryAlertRes, err error)
	BatchProcessInventoryAlerts(ctx context.Context, req *v1.BatchProcessInventoryAlertsReq) (res *v1.BatchProcessInventoryAlertsRes, err error)
	CheckStockLevels(ctx context.Context, req *v1.CheckStockLevelsReq) (res *v1.CheckStockLevelsRes, err error)
	GetInventoryOverview(ctx context.Context, req *v1.GetInventoryOverviewReq) (res *v1.GetInventoryOverviewRes, err error)
	GetInventoryStatistics(ctx context.Context, req *v1.GetInventoryStatisticsReq) (res *v1.GetInventoryStatisticsRes, err error)
	GetInventoryMetrics(ctx context.Context, req *v1.GetInventoryMetricsReq) (res *v1.GetInventoryMetricsRes, err error)
	GetStockMovementHistory(ctx context.Context, req *v1.GetStockMovementHistoryReq) (res *v1.GetStockMovementHistoryRes, err error)
}
