package order

import (
	"context"

	"goframe-template-single/api/order/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// ConfirmOrder 确认收货请求
func (c *ControllerV1) ConfirmOrder(ctx context.Context, req *v1.ConfirmOrderReq) (res *v1.ConfirmOrderRes, err error) {
	// 构建服务输入参数
	input := &model.OrderConfirmInput{
		Id:     req.Id,
		UserId: req.UserId,
	}

	// 调用服务层确认收货
	err = service.OrderSimple().Confirm(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	return &v1.ConfirmOrderRes{
		Success: true,
	}, nil
}
