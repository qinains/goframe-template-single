package order

import (
	"context"

	"goframe-template-single/api/order/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// OrderStatistics 订单统计请求
func (c *ControllerV1) OrderStatistics(ctx context.Context, req *v1.OrderStatisticsReq) (res *v1.OrderStatisticsRes, err error) {
	// 构建服务输入参数
	input := &model.OrderStatisticsInput{
		UserId: req.UserId,
	}

	// 调用服务层获取订单统计
	output, err := service.OrderSimple().GetStatistics(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	return &v1.OrderStatisticsRes{
		TotalCount:     output.TotalCount,
		PendingCount:   output.PendingCount,
		PaidCount:      output.PaidCount,
		ShippedCount:   output.ShippedCount,
		DeliveredCount: output.DeliveredCount,
		CompletedCount: output.CompletedCount,
		CancelledCount: output.CancelledCount,
		TotalAmount:    output.TotalAmount,
	}, nil
}
