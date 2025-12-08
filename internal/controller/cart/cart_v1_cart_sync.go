package cart

import (
	"context"
	"time"

	v1 "goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CartSync 同步购物车请求
func (c *ControllerV1) CartSync(ctx context.Context, req *v1.CartSyncReq) (res *v1.CartSyncRes, err error) {
	// 参数验证
	if req.UserId == 0 {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}
	if len(req.Items) == 0 {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 构建同步输入
	syncItems := make([]model.CartSyncItemInput, 0, len(req.Items))
	for _, item := range req.Items {
		if item.ProductId == 0 || item.Quantity <= 0 {
			return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
		}
		syncItems = append(syncItems, model.CartSyncItemInput{
			ProductId: item.ProductId,
			SkuId:     item.SkuId,
			Quantity:  item.Quantity,
			Action:    item.Action,
		})
	}

	// 调用服务层同步购物车
	syncOutput, err := service.Cart().Sync(ctx, &model.CartSyncInput{
		UserId: req.UserId,
		Items:  syncItems,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartUpdateFailed, err)
	}

	// 获取同步后的购物车信息
	cartOutput, err := service.Cart().List(ctx, &model.CartListInput{
		UserId: req.UserId,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartListFailed, err)
	}

	// 转换为API响应格式
	cartItems := make([]v1.CartItemRes, 0, len(cartOutput.Items))
	for _, item := range cartOutput.Items {
		cartItems = append(cartItems, v1.CartItemRes{
			Id:             item.Id,
			UserId:         req.UserId,
			ProductId:      item.ProductId,
			SkuId:          item.SkuId,
			Quantity:       item.Quantity,
			UnitPrice:      item.Subtotal / float64(item.Quantity), // 计算单价
			TotalPrice:     item.Subtotal,
			DiscountAmount: 0, // 当前版本暂不支持优惠券折扣
			FinalPrice:     item.Subtotal,
			BusinessType:   "physical", // 默认值
			Notes:          "",         // 模型中没有这个字段
			IsValid:        item.IsValid,
			InvalidReason:  item.InvalidMsg,
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
		})
	}

	// 构建响应
	res = &v1.CartSyncRes{
		Success:       syncOutput.Success,
		ConflictItems: syncOutput.ConflictItems,
		Cart: v1.GetCartRes{
			UserId:           req.UserId,
			Items:            cartItems,
			ItemCount:        cartOutput.TotalItems,
			TotalQuantity:    cartOutput.TotalQuantity,
			Subtotal:         cartOutput.Subtotal,
			DiscountAmount:   0, // 当前版本暂不支持优惠券和运费计算
			ShippingFee:      0,
			TotalAmount:      cartOutput.TotalAmount,
			ValidItemCount:   cartOutput.TotalItems, // 当前版本所有商品均视为有效
			InvalidItemCount: 0,
			SelectedCount:    cartOutput.TotalItems, // 默认全部选中
			SelectedAmount:   cartOutput.TotalAmount,
			UpdatedAt:        time.Now(),
		},
		Message: syncOutput.Message,
	}

	return res, nil
}
