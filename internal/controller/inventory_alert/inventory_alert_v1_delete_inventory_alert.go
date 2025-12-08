package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) DeleteInventoryAlert(ctx context.Context, req *v1.DeleteInventoryAlertReq) (res *v1.DeleteInventoryAlertRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.DeleteInventoryAlertInput{
		Id: req.Id,
	}

	// 调用服务层删除库存预警
	serviceOutput, err := service.InventoryAlert().DeleteInventoryAlert(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 返回结果
	return &v1.DeleteInventoryAlertRes{
		Success: serviceOutput.Success,
		Message: serviceOutput.Message,
	}, nil
}
