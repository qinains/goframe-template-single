package cart

import (
	"context"

	v1 "goframe-template-single/api/cart/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CartCalculate 购物车金额计算请求
func (c *ControllerV1) CartCalculate(ctx context.Context, req *v1.CartCalculateReq) (res *v1.CartCalculateRes, err error) {
	// 参数验证
	if req.UserId == 0 {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 调用服务层计算购物车金额
	calculateOutput, err := service.Cart().Calculate(ctx, &model.CartCalculateInput{
		UserId:       req.UserId,
		ItemIds:      req.ItemIds,
		CouponCode:   req.CouponCode,
		ShippingInfo: (*model.CalculateShippingInput)(req.ShippingInfo),
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CartCalculateFailed, err)
	}

	// 转换为API响应
	res = &v1.CartCalculateRes{
		Items:              convertToCalculateItemsRes(calculateOutput.Items),
		Subtotal:           calculateOutput.Subtotal,
		DiscountAmount:     calculateOutput.DiscountAmount,
		CouponDiscount:     calculateOutput.CouponDiscount,
		ShippingFee:        calculateOutput.ShippingFee,
		TotalAmount:        calculateOutput.TotalAmount,
		SavedAmount:        calculateOutput.SavedAmount,
		FreeShipping:       calculateOutput.FreeShipping,
		FreeShippingAmount: calculateOutput.FreeShippingAmount,
	}

	return res, nil
}

// convertToCalculateItemsRes 转换计算商品结果
func convertToCalculateItemsRes(items []model.CalculateItemOutput) []v1.CalculateItemRes {
	res := make([]v1.CalculateItemRes, len(items))
	for i, item := range items {
		res[i] = v1.CalculateItemRes{
			Id:             item.Id,
			ProductId:      item.ProductId,
			ProductName:    item.ProductName,
			ProductImage:   item.ProductImage,
			Quantity:       item.Quantity,
			UnitPrice:      item.UnitPrice,
			OriginalPrice:  item.OriginalPrice,
			TotalPrice:     item.TotalPrice,
			DiscountAmount: item.DiscountAmount,
			FinalPrice:     item.FinalPrice,
			IsValid:        item.IsValid,
			InvalidReason:  item.InvalidReason,
		}
	}
	return res
}
