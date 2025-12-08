package order

import (
	"context"

	"goframe-template-single/api/order/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// UpdateOrderStatus 订单状态更新请求
func (c *ControllerV1) UpdateOrderStatus(ctx context.Context, req *v1.UpdateOrderStatusReq) (res *v1.UpdateOrderStatusRes, err error) {
	// 构建服务输入参数
	input := &model.OrderStatusUpdateInput{
		Id:         req.Id,
		UserId:     req.UserId,
		Status:     req.Status,
		PaymentNo:  req.PaymentNo,
		TrackingNo: req.TrackingNo,
		CompanyId:  req.CompanyId,
		Remark:     req.Remark,
	}

	// 调用服务层更新订单状态
	err = service.OrderSimple().UpdateStatus(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	return &v1.UpdateOrderStatusRes{
		Success: true,
	}, nil
}
