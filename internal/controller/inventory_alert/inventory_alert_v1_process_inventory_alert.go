package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) ProcessInventoryAlert(ctx context.Context, req *v1.ProcessInventoryAlertReq) (res *v1.ProcessInventoryAlertRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.ProcessInventoryAlertInput{
		AlertId:     req.Id,
		Action:      req.Action,
		ProcessedBy: req.ProcessedBy,
		Notes:       req.Notes,
	}

	// 调用服务层处理库存预警
	serviceOutput, err := service.InventoryAlert().ProcessInventoryAlert(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 返回结果
	return &v1.ProcessInventoryAlertRes{
		Success:     serviceOutput.Success,
		Message:     serviceOutput.Message,
		ActionTaken: serviceOutput.ActionTaken,
		Result:      serviceOutput.Result,
		ProcessedAt: serviceOutput.ProcessedAt,
	}, nil
}
