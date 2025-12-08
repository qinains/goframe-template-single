package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) GetInventoryStatistics(ctx context.Context, req *v1.GetInventoryStatisticsReq) (res *v1.GetInventoryStatisticsRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.GetInventoryStatisticsInput{
		WarehouseId: req.WarehouseId,
		CategoryId:  req.CategoryId,
	}

	// 调用服务层获取库存统计
	serviceOutput, err := service.InventoryAlert().GetInventoryStatistics(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	statistics := serviceOutput.Statistics
	if statistics == nil {
		return &v1.GetInventoryStatisticsRes{
			Statistics: nil,
		}, nil
	}

	// 构建并返回统计信息
	apiStatistics := &v1.InventoryStatistics{
		TotalProducts:        statistics.TotalProducts,
		TotalStock:           statistics.TotalStock,
		LowStockProducts:     statistics.LowStockProducts,
		OutOfStockProducts:   statistics.OutOfStockProducts,
		ActiveAlerts:         statistics.ActiveAlerts,
		TodayTriggeredAlerts: statistics.TodayTriggeredAlerts,
		HealthScore:          statistics.HealthScore,
		UpdatedAt:            statistics.UpdatedAt,
	}

	return &v1.GetInventoryStatisticsRes{
		Statistics: apiStatistics,
	}, nil
}
