package order

import (
	"context"

	"goframe-template-single/api/order/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CancelOrder 取消订单请求
func (c *ControllerV1) CancelOrder(ctx context.Context, req *v1.CancelOrderReq) (res *v1.CancelOrderRes, err error) {
	// 构建服务输入参数
	input := &model.OrderCancelInput{
		Id:     req.Id,
		UserId: req.UserId,
		Reason: req.Reason,
	}

	// 调用服务层取消订单
	err = service.OrderSimple().Cancel(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	return &v1.CancelOrderRes{
		Success: true,
	}, nil
}
