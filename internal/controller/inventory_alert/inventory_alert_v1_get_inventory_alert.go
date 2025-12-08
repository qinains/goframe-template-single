package inventory_alert

import (
	"context"

	"goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) GetInventoryAlert(ctx context.Context, req *v1.GetInventoryAlertReq) (res *v1.GetInventoryAlertRes, err error) {
	// 构建服务层输入参数
	serviceInput := &model.GetInventoryAlertInput{
		Id: req.Id,
	}

	// 调用服务层获取库存预警详情
	_, err = service.InventoryAlert().GetInventoryAlert(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 转换AlertDetail为API响应结构 - 暂时简化，直接返回空数据
	return &v1.GetInventoryAlertRes{
		Alert: nil,
	}, nil
}
