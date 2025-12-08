package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) UpdateInventoryAlert(ctx context.Context, req *v1.UpdateInventoryAlertReq) (res *v1.UpdateInventoryAlertRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.UpdateInventoryAlertInput{
		Id:            req.Id,
		Name:          req.Name,
		Level:         req.Level,
		Description:   req.Description,
		TriggerRule:   req.TriggerRule,
		NotifyMethods: req.NotifyMethods,
		NotifyUsers:   req.NotifyUsers,
		NotifyRoles:   req.NotifyRoles,
		IsActive:      req.IsActive,
		Priority:      nil, // 从API中获取
	}

	// 调用服务层更新库存预警
	serviceOutput, err := service.InventoryAlert().UpdateInventoryAlert(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 返回结果
	return &v1.UpdateInventoryAlertRes{
		Success: serviceOutput.Success,
		Message: serviceOutput.Message,
	}, nil
}
