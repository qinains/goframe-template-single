package cart

import (
	"context"

	v1 "goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// AddCartItem 添加购物车商品请求
func (c *ControllerV1) AddCartItem(ctx context.Context, req *v1.AddCartItemReq) (res *v1.AddCartItemRes, err error) {
	// 从token中获取用户ID，如果API没有携带userId参数的话
	userId := req.UserId
	if userId == 0 {
		// 尝试从上下文中获取用户ID
		userId = service.Middleware().GetUserId(ctx)
	}

	if userId == 0 {
		return nil, errcode.New(ctx, errcode.UserNotLoggedIn)
	}

	// 构建服务输入参数
	input := &model.CartAddInput{
		UserId:    userId,
		ProductId: req.ProductId,
		SkuId:     req.SkuId,
		Quantity:  req.Quantity,
	}

	// 调用服务层
	err = service.Cart().Add(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构建响应
	res = &v1.AddCartItemRes{
		Success: true,
		Message: "添加购物车成功",
	}

	return res, nil
}
