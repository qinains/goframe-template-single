package cart

import (
	"context"

	"goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// UpdateCartItem 更新购物车商品请求
func (c *ControllerV1) UpdateCartItem(ctx context.Context, req *v1.UpdateCartItemReq) (res *v1.UpdateCartItemRes, err error) {
	// 调用服务层
	result, err := service.Cart().Update(ctx, &model.CartUpdateInput{
		Id:       req.Id,
		UserId:   req.UserId,
		Quantity: req.Quantity,
		Notes:    req.Notes,
		Selected: req.Selected,
	})
	if err != nil {
		return nil, err
	}

	return &v1.UpdateCartItemRes{
		Success: result.Success,
		Message: result.Message,
	}, nil
}
