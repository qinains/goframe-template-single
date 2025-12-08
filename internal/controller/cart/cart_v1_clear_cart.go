package cart

import (
	"context"

	"goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// ClearCart 清空购物车请求
func (c *ControllerV1) ClearCart(ctx context.Context, req *v1.ClearCartReq) (res *v1.ClearCartRes, err error) {
	// 调用服务层
	result, err := service.Cart().Clear(ctx, &model.CartClearInput{
		UserId:       req.UserId,
		BusinessType: req.BusinessType,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ClearCartRes{
		Success:      result.Success,
		ClearedCount: result.ClearedCount,
		Message:      result.Message,
	}, nil
}
