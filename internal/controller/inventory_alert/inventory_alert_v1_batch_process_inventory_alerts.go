package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) BatchProcessInventoryAlerts(ctx context.Context, req *v1.BatchProcessInventoryAlertsReq) (res *v1.BatchProcessInventoryAlertsRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.BatchProcessInventoryAlertsInput{
		AlertIds:    req.AlertIds,
		Action:      req.Action,
		ProcessedBy: req.ProcessedBy,
		Notes:       req.Notes,
	}

	// 调用服务层批量处理库存预警
	serviceOutput, err := service.InventoryAlert().BatchProcessInventoryAlerts(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 转换处理结果为API响应结构
	results := make([]v1.ProcessResult, 0, len(serviceOutput.Results))
	for _, result := range serviceOutput.Results {
		results = append(results, v1.ProcessResult{
			AlertId:     result.AlertId,
			Status:      result.Status,
			Error:       result.Error,
			ActionTaken: result.ActionTaken,
		})
	}

	// 返回结果
	return &v1.BatchProcessInventoryAlertsRes{
		SuccessCount:   serviceOutput.SuccessCount,
		FailedCount:    serviceOutput.FailedCount,
		ProcessedCount: serviceOutput.ProcessedCount,
		SkippedCount:   serviceOutput.SkippedCount,
		Results:        results,
		Message:        serviceOutput.Message,
	}, nil
}
