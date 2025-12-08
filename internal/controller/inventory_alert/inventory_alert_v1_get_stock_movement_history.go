package inventory_alert

import (
	"context"

	v1 "goframe-template-single/api/inventory_alert/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) GetStockMovementHistory(ctx context.Context, req *v1.GetStockMovementHistoryReq) (res *v1.GetStockMovementHistoryRes, err error) {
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
	serviceInput := &model.GetStockMovementHistoryInput{
		Page:        page,
		Size:        size,
		ProductId:   req.ProductId,
		SkuId:       req.SkuId,
		WarehouseId: req.WarehouseId,
		ChangeType:  req.ChangeType,
		Reason:      req.Reason,
		OperatorId:  req.OperatorId,
		StartAt:     req.StartAt,
		EndAt:       req.EndAt,
	}

	// 调用服务层获取库存变动历史
	serviceOutput, err := service.InventoryAlert().GetStockMovementHistory(ctx, serviceInput)
	if err != nil {
		return nil, err
	}

	// 转换库存变动记录为API响应结构
	stockMovementList := make([]*v1.StockMovementRecord, 0, len(serviceOutput.List))
	for _, record := range serviceOutput.List {
		stockMovementList = append(stockMovementList, &v1.StockMovementRecord{
			Id:            record.Id,
			ProductId:     record.ProductId,
			ProductName:   record.ProductName,
			SkuId:         record.SkuId,
			SkuName:       record.SkuName,
			WarehouseId:   record.WarehouseId,
			WarehouseName: record.WarehouseName,
			ChangeType:    record.ChangeType,
			Quantity:      record.Quantity,
			BeforeStock:   record.BeforeStock,
			AfterStock:    record.AfterStock,
			Reason:        record.Reason,
			OperatorId:    record.OperatorId,
			OperatorName:  record.OperatorName,
			ReferenceId:   record.ReferenceId,
			Remark:        record.Remark,
			OperateAt:     record.OperateAt,
		})
	}

	// 返回结果
	return &v1.GetStockMovementHistoryRes{
		List:  stockMovementList,
		Total: serviceOutput.Total,
		Page:  page,
		Size:  size,
	}, nil
}
