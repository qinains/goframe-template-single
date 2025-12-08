package cart

import (
	"context"

	v1 "goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// MergeCart 合并购物车 - 合并游客购物车到用户购物车
func (c *ControllerV1) MergeCart(ctx context.Context, req *v1.MergeCartReq) (res *v1.MergeCartRes, err error) {
	// 参数验证
	if req.UserId == 0 {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}
	if len(req.GuestItems) == 0 {
		return &v1.MergeCartRes{
			Success:    true,
			Message:    "没有需要合并的商品",
			TotalItems: 0,
		}, nil
	}

	// 简化实现：直接调用购物车的Sync方法来合并商品
	cartItems := make([]model.CartSyncItemInput, 0, len(req.GuestItems))
	for _, item := range req.GuestItems {
		cartItems = append(cartItems, model.CartSyncItemInput{
			ProductId: item.ProductId,
			SkuId:     item.SkuId,
			Quantity:  item.Quantity,
			Action:    "add",
		})
	}

	// 调用购物车同步服务
	syncOutput, err := service.Cart().Sync(ctx, &model.CartSyncInput{
		UserId: req.UserId,
		Items:  cartItems,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartUpdateFailed, err)
	}

	// 构建响应
	res = &v1.MergeCartRes{
		Success:      syncOutput.Success,
		AddedItems:   syncOutput.ConflictItems, // 当前版本将冲突商品作为新增处理
		UpdatedItems: []uint64{},               // 当前版本暂不处理更新状态
		FailedItems:  []uint64{},               // 当前版本暂不处理失败状态
		TotalItems:   len(cartItems),
		Message:      syncOutput.Message,
	}

	return res, nil
}
