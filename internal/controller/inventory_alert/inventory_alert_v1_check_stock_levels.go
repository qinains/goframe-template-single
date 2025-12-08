package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) CheckStockLevels(ctx context.Context, req *v1.CheckStockLevelsReq) (res *v1.CheckStockLevelsRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.CheckStockLevelsInput{
		ProductId: req.ProductId,
	}

	// 调用服务层检查库存水平
	serviceOutput, err := service.InventoryAlert().CheckStockLevels(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 转换触发的预警详情为API响应结构
	triggeredDetails := make([]*v1.TriggeredAlert, 0, len(serviceOutput.TriggeredDetails))
	for _, detail := range serviceOutput.TriggeredDetails {
		triggeredDetails = append(triggeredDetails, &v1.TriggeredAlert{
			AlertId:     detail.AlertId,
			ProductId:   detail.ProductId,
			AlertType:   detail.AlertType,
			Message:     detail.Message,
			TriggerData: detail.TriggerData,
			TriggerAt:   detail.TriggerAt,
		})
	}

	// 返回结果
	return &v1.CheckStockLevelsRes{
		CheckedAlerts:    serviceOutput.CheckedAlerts,
		TriggeredAlerts:  serviceOutput.TriggeredAlerts,
		TriggeredDetails: triggeredDetails,
		Message:          serviceOutput.Message,
	}, nil
}
