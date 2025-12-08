package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) GetInventoryMetrics(ctx context.Context, req *v1.GetInventoryMetricsReq) (res *v1.GetInventoryMetricsRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.GetInventoryMetricsInput{
		Metrics:       req.Metrics,
		ProductId:     req.ProductId,
		CategoryId:    req.CategoryId,
		WarehouseId:   req.WarehouseId,
		SupplierId:    req.SupplierId,
		Period:        req.Period,
		StartAt:       req.StartAt,
		EndAt:         req.EndAt,
		ComparePeriod: req.ComparePeriod,
	}

	// 调用服务层获取库存指标
	serviceOutput, err := service.InventoryAlert().GetInventoryMetrics(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 转换指标数据为API响应结构
	metricsData := make([]v1.InventoryMetricsData, 0, len(serviceOutput.MetricsData))
	for _, data := range serviceOutput.MetricsData {
		metricsData = append(metricsData, v1.InventoryMetricsData{
			Metric:        data.Metric,
			MetricName:    data.MetricName,
			CurrentValue:  data.CurrentValue,
			PreviousValue: data.PreviousValue,
			ChangeRate:    data.ChangeRate,
			Unit:          data.Unit,
			Status:        data.Status,
			Description:   data.Description,
		})
	}

	// 转换对比数据为API响应结构
	metricsComparison := make(map[string]v1.InventoryMetricComparison)
	for key, comparison := range serviceOutput.Comparison.MetricsComparison {
		metricsComparison[key] = v1.InventoryMetricComparison{
			CurrentPeriod: comparison.CurrentPeriod,
			ComparePeriod: comparison.ComparePeriod,
			ChangePercent: comparison.ChangePercent,
			ChangeAmount:  comparison.ChangeAmount,
			Trend:         comparison.Trend,
		}
	}

	// 构建并返回指标数据
	apiComparison := v1.InventoryComparison{
		Period:            serviceOutput.Comparison.Period,
		MetricsComparison: metricsComparison,
	}

	return &v1.GetInventoryMetricsRes{
		MetricsData: metricsData,
		Comparison:  apiComparison,
	}, nil
}
