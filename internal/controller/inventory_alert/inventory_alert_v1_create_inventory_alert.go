package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) CreateInventoryAlert(ctx context.Context, req *v1.CreateInventoryAlertReq) (res *v1.CreateInventoryAlertRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.CreateInventoryAlertInput{
		Name:          req.Name,
		Type:          req.Type,
		Level:         req.Level,
		Description:   req.Description,
		ProductId:     req.ProductId,
		CategoryId:    nil, // 从API中获取
		SkuId:         req.SkuId,
		WarehouseId:   req.WarehouseId,
		TriggerType:   req.TriggerType,
		TriggerRule:   req.TriggerRule,
		NotifyMethods: req.NotifyMethods,
		NotifyUsers:   req.NotifyUsers,
		NotifyRoles:   req.NotifyRoles,
		IsActive:      req.IsActive,
		Priority:      5, // 默认优先级
	}

	// 调用服务层创建库存预警
	serviceOutput, err := service.InventoryAlert().CreateInventoryAlert(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 返回结果
	return &v1.CreateInventoryAlertRes{
		AlertId: serviceOutput.AlertId,
		Success: serviceOutput.Success,
		Message: serviceOutput.Message,
	}, nil
}
