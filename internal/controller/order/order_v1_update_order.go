package order

import (
	"context"

	"goframe-template-single/api/order/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// UpdateOrder 更新订单请求
func (c *ControllerV1) UpdateOrder(ctx context.Context, req *v1.UpdateOrderReq) (res *v1.UpdateOrderRes, err error) {
	// 构建服务输入参数
	input := &model.OrderUpdateInput{
		Id:            req.Id,
		UserId:        req.UserId,
		ReceiverName:  req.ReceiverName,
		ReceiverPhone: req.ReceiverPhone,
		Province:      req.Province,
		City:          req.City,
		District:      req.District,
		Address:       req.Address,
		ZipCode:       req.ZipCode,
		Remark:        req.Remark,
	}

	// 调用服务层更新订单
	_, err = service.OrderSimple().Update(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	return &v1.UpdateOrderRes{
		Success: true,
	}, nil
}
