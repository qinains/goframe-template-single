package inventory_alert

import (
	"context"

	v1 "goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) GetInventoryAlertList(ctx context.Context, req *v1.GetInventoryAlertListReq) (res *v1.GetInventoryAlertListRes, err error) {
	// 设置默认分页参数
	page := req.Page
	size := req.Size
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}

	// 构建服务层输入参数
	serviceInput := &model.GetInventoryAlertListInput{
		Page:        page,
		Size:        size,
		Type:        req.Type,
		Level:       req.Level,
		Status:      req.Status,
		ProductId:   req.ProductId,
		CategoryId:  req.CategoryId,
		WarehouseId: req.WarehouseId,
		IsActive:    req.IsActive,
		StartAt:     req.StartAt,
		EndAt:       req.EndAt,
		Keyword:     req.Keyword,
	}

	// 调用服务层获取库存预警列表
	serviceOutput, err := service.InventoryAlert().GetInventoryAlertList(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 转换为API响应结构 - 暂时简化，直接返回空数据
	return &v1.GetInventoryAlertListRes{
		List:  []*v1.InventoryAlertItem{},
		Total: serviceOutput.Total,
		Page:  page,
		Size:  size,
	}, nil
}
