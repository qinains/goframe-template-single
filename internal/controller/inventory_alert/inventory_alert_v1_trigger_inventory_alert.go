package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) TriggerInventoryAlert(ctx context.Context, req *v1.TriggerInventoryAlertReq) (res *v1.TriggerInventoryAlertRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.TriggerInventoryAlertInput{
		AlertId:     req.AlertId,
		TriggerType: req.TriggerType,
		TriggerData: req.TriggerData,
		ProductData: req.ProductData,
		Message:     req.Message,
	}

	// 调用服务层触发库存预警
	serviceOutput, err := service.InventoryAlert().TriggerInventoryAlert(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 返回结果
	return &v1.TriggerInventoryAlertRes{
		AlertHistoryId: serviceOutput.AlertHistoryId,
		Success:        serviceOutput.Success,
		Message:        serviceOutput.Message,
	}, nil
}
