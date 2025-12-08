package order

import (
	"context"

	v1 "goframe-template-single/api/order/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// ListOrder 获取订单列表请求
func (c *ControllerV1) ListOrder(ctx context.Context, req *v1.ListOrderReq) (res *v1.ListOrderRes, err error) {
	// 调用业务层获取订单列表
	orders, err := service.OrderSimple().List(ctx, &model.OrderListInput{
		UserId: req.UserId,
		Page:   req.Page,
		Size:   req.Size,
		Status: req.Status,
	})
	if err != nil {
		return nil, err
	}

	// 转换业务层模型到API响应模型
	list := make([]*v1.OrderDetailRes, 0, len(orders.List))
	for _, order := range orders.List {
		orderRes := convertOrderDetailToAPI(order)
		list = append(list, orderRes)
	}

	return &v1.ListOrderRes{
		List:  list,
		Total: orders.Total,
		Page:  orders.Page,
	}, nil
}
