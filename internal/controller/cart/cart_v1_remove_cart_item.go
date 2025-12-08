package cart

import (
	"context"

	"goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// RemoveCartItem 移除购物车商品请求
func (c *ControllerV1) RemoveCartItem(ctx context.Context, req *v1.RemoveCartItemReq) (res *v1.RemoveCartItemRes, err error) {
	// 调用服务层
	result, err := service.Cart().Remove(ctx, &model.CartRemoveInput{
		Id:     req.Id,
		UserId: req.UserId,
	})
	if err != nil {
		return nil, err
	}

	return &v1.RemoveCartItemRes{
		Success: result.Success,
		Message: result.Message,
	}, nil
}
