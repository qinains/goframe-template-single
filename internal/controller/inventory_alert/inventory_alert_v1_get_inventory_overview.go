package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) GetInventoryOverview(ctx context.Context, req *v1.GetInventoryOverviewReq) (res *v1.GetInventoryOverviewRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.GetInventoryOverviewInput{
		WarehouseId: req.WarehouseId,
		CategoryId:  req.CategoryId,
		SupplierId:  req.SupplierId,
		AsOfDate:    req.AsOfDate,
	}

	// 调用服务层获取库存概览
	serviceOutput, err := service.InventoryAlert().GetInventoryOverview(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	overview := serviceOutput.Overview
	if overview == nil {
		return &v1.GetInventoryOverviewRes{
			Overview: nil,
		}, nil
	}

	// 转换分类分布为API响应结构
	categoryBreakdown := make([]v1.InventoryCategoryBreakdown, 0, len(overview.CategoryBreakdown))
	for _, item := range overview.CategoryBreakdown {
		categoryBreakdown = append(categoryBreakdown, v1.InventoryCategoryBreakdown{
			CategoryId:    item.CategoryId,
			CategoryName:  item.CategoryName,
			ProductCount:  item.ProductCount,
			TotalValue:    item.TotalValue,
			StockCount:    item.StockCount,
			LowStockCount: item.LowStockCount,
		})
	}

	// 转换仓库分布为API响应结构
	warehouseBreakdown := make([]v1.InventoryWarehouseBreakdown, 0, len(overview.WarehouseBreakdown))
	for _, item := range overview.WarehouseBreakdown {
		warehouseBreakdown = append(warehouseBreakdown, v1.InventoryWarehouseBreakdown{
			WarehouseId:     item.WarehouseId,
			WarehouseName:   item.WarehouseName,
			ProductCount:    item.ProductCount,
			TotalValue:      item.TotalValue,
			StockCount:      item.StockCount,
			UtilizationRate: item.UtilizationRate,
		})
	}

	// 转换最近预警为API响应结构
	recentAlerts := make([]v1.RecentInventoryAlert, 0, len(overview.RecentAlerts))
	for _, alert := range overview.RecentAlerts {
		recentAlerts = append(recentAlerts, v1.RecentInventoryAlert{
			AlertId:     alert.AlertId,
			AlertName:   alert.AlertName,
			Type:        alert.Type,
			Level:       alert.Level,
			ProductInfo: alert.ProductInfo,
			TriggerAt:   alert.TriggerAt,
			Status:      alert.Status,
		})
	}

	// 转换趋势数据为API响应结构
	trendData := make([]v1.InventoryTrendData, 0, len(overview.TrendData))
	for _, data := range overview.TrendData {
		trendData = append(trendData, v1.InventoryTrendData{
			Date:       data.Date,
			TotalValue: data.TotalValue,
			StockCount: data.StockCount,
			LowStock:   data.LowStock,
			OutStock:   data.OutStock,
		})
	}

	// 构建并返回概览数据 - 暂时简化，只包含基本字段
	apiOverview := &v1.InventoryOverviewData{
		TotalProducts:      overview.TotalProducts,
		LowStockProducts:   overview.LowStockProducts,
		OutOfStockProducts: overview.OutOfStockProducts,
		CategoryBreakdown:  categoryBreakdown,
		WarehouseBreakdown: warehouseBreakdown,
		RecentAlerts:       recentAlerts,
		TrendData:          trendData,
	}

	return &v1.GetInventoryOverviewRes{
		Overview: apiOverview,
	}, nil
}
