package order

import (
	"context"

	"goframe-template-single/api/order/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CalculateOrder 订单金额计算请求
func (c *ControllerV1) CalculateOrder(ctx context.Context, req *v1.CalculateOrderReq) (res *v1.CalculateOrderRes, err error) {
	// 转换请求参数到业务层模型
	items := make([]*model.OrderCreateItemInput, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, &model.OrderCreateItemInput{
			ProductId: item.ProductId,
			SkuId:     item.SkuId,
			Quantity:  item.Quantity,
		})
	}

	var shippingInfo *model.OrderShippingInput
	if req.ShippingInfo != nil {
		shippingInfo = &model.OrderShippingInput{
			ReceiverName:  req.ShippingInfo.ReceiverName,
			ReceiverPhone: req.ShippingInfo.ReceiverPhone,
			Province:      req.ShippingInfo.Province,
			City:          req.ShippingInfo.City,
			District:      req.ShippingInfo.District,
			Address:       req.ShippingInfo.Address,
			ZipCode:       req.ShippingInfo.ZipCode,
		}
	}

	calculateInput := &model.OrderCalculateInput{
		UserId:       req.UserId,
		Items:        items,
		ShippingInfo: shippingInfo,
		CouponCode:   req.CouponCode,
	}

	// 调用业务层计算订单金额
	output, err := service.OrderSimple().Calculate(ctx, calculateInput)
	if err != nil {
		return nil, err
	}

	// 转换业务层模型到API响应模型
	list := make([]*v1.CalculateOrderItemRes, 0, len(output.Items))
	for _, item := range output.Items {
		itemRes := &v1.CalculateOrderItemRes{
			ProductId:     item.ProductId,
			SkuId:         item.SkuId,
			ProductName:   item.ProductName,
			SkuName:       item.SkuName,
			ProductImage:  item.ProductImage,
			SpecSelection: item.SpecSelection,
			Quantity:      item.Quantity,
			UnitPrice:     item.UnitPrice,
			TotalPrice:    item.TotalPrice,
			StockQuantity: item.StockQuantity,
			IsValid:       item.IsValid,
			InvalidReason: item.InvalidReason,
		}
		list = append(list, itemRes)
	}

	return &v1.CalculateOrderRes{
		Items:          list,
		Subtotal:       output.Subtotal,
		ShippingFee:    output.ShippingFee,
		DiscountAmount: output.DiscountAmount,
		CouponAmount:   output.CouponAmount,
		CanUseCoupon:   output.CanUseCoupon,
		TotalAmount:    output.TotalAmount,
	}, nil
}
