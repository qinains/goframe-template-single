package shipping

import (
	"context"

	"goframe-template-single/api/shipping/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CreateShipping 创建物流请求
func (c *ControllerV1) CreateShipping(ctx context.Context, req *v1.CreateShippingReq) (res *v1.CreateShippingRes, err error) {
	// 构建服务输入参数
	input := &model.ShippingCreateInput{
		OrderNo:         req.OrderNo,
		ShippingCompany: req.ShippingCompany,
		ShippingAddress: req.ShippingAddress,
		ReceiverName:    req.ReceiverName,
		ReceiverPhone:   req.ReceiverPhone,
		ReceiverAddress: req.ReceiverAddress,
		EstimatedDays:   req.EstimatedDays,
		ShippingFee:     req.ShippingFee,
	}

	// 调用服务层创建物流
	output, err := service.Shipping().Create(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	return &v1.CreateShippingRes{
		ShippingNo: output.ShippingNo,
		Status:     output.Status,
		Message:    output.Message,
	}, nil
}
