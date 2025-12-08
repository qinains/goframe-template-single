package cart

import (
	"context"
	"time"

	v1 "goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CartStatistics 购物车统计请求
func (c *ControllerV1) CartStatistics(ctx context.Context, req *v1.CartStatisticsReq) (res *v1.CartStatisticsRes, err error) {
	// 调用服务层
	result, err := service.Cart().Statistics(ctx, &model.CartStatisticsInput{
		UserId: req.UserId,
	})
	if err != nil {
		return nil, err
	}

	// 转换时间字段
	var lastUpdatedAt *time.Time
	if result.LastUpdated != "" {
		if parsedTime, err := time.Parse("2006-01-02 15:04:05", result.LastUpdated); err == nil {
			lastUpdatedAt = &parsedTime
		}
	}

	return &v1.CartStatisticsRes{
		TotalItems:     result.TotalItems,
		TotalQuantity:  result.TotalQuantity,
		TotalAmount:    result.TotalAmount,
		ValidItems:     result.ValidItems,
		ValidAmount:    result.ValidAmount,
		InvalidItems:   result.InvalidItems,
		SelectedItems:  result.SelectedItems,
		SelectedAmount: result.SelectedAmount,
		PhysicalItems:  result.PhysicalItems,
		DigitalItems:   result.DigitalItems,
		VirtualItems:   result.VirtualItems,
		LastUpdatedAt:  lastUpdatedAt,
	}, nil
}
