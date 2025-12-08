package order

import (
	"context"

	"goframe-template-single/api/order/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// GetOrder 获取订单请求
func (c *ControllerV1) GetOrder(ctx context.Context, req *v1.GetOrderReq) (res *v1.GetOrderRes, err error) {
	// 调用业务层获取订单详情
	order, err := service.OrderSimple().Get(ctx, &model.OrderGetInput{
		Id:     req.Id,
		UserId: req.UserId,
	})
	if err != nil {
		return nil, err
	}

	// 转换业务层模型到API响应模型
	orderRes := convertOrderDetailToAPI(order)

	return &v1.GetOrderRes{
		Order: orderRes,
	}, nil
}

// convertOrderDetailToAPI 转换订单详情模型到API响应模型
func convertOrderDetailToAPI(order *model.OrderOutput) *v1.OrderDetailRes {
	// 转换订单商品
	items := make([]*v1.OrderItemRes, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, &v1.OrderItemRes{
			Id:               item.Id,
			OrderId:          item.OrderId,
			ProductId:        item.ProductId,
			SkuId:            item.SkuId,
			ProductName:      item.ProductName,
			SkuName:          item.SkuName,
			ProductImage:     item.ProductImage,
			SpecSelection:    item.SpecSelection,
			Quantity:         item.Quantity,
			UnitPrice:        item.UnitPrice,
			TotalPrice:       item.TotalPrice,
			BusinessType:     item.BusinessType,
			RequiresShipping: item.RequiresShipping,
		})
	}

	// 转换支付信息
	var paymentInfo *v1.OrderPaymentRes
	if order.PaymentInfo != nil {
		paymentInfo = &v1.OrderPaymentRes{
			Id:            order.PaymentInfo.Id,
			OrderId:       order.PaymentInfo.OrderId,
			PaymentMethod: order.PaymentInfo.PaymentMethod,
			PaymentNo:     order.PaymentInfo.PaymentNo,
			Amount:        order.PaymentInfo.Amount,
			Status:        order.PaymentInfo.Status,
			PayAt:         order.PaymentInfo.PayAt,
		}
	}

	// 转换物流信息
	var shipping *v1.OrderShippingRes
	if order.Shipping != nil {
		shipping = &v1.OrderShippingRes{
			Id:          order.Shipping.Id,
			OrderId:     order.Shipping.OrderId,
			CompanyId:   order.Shipping.CompanyId,
			CompanyName: order.Shipping.CompanyName,
			TrackingNo:  order.Shipping.TrackingNo,
			Status:      order.Shipping.Status,
			LastUpdate:  order.Shipping.LastUpdate,
		}
	}

	// 转换收货信息
	var shippingInfo *v1.CreateOrderShippingReq
	if order.ShippingInfo != nil {
		shippingInfo = &v1.CreateOrderShippingReq{
			ReceiverName:  order.ShippingInfo.ReceiverName,
			ReceiverPhone: order.ShippingInfo.ReceiverPhone,
			Province:      order.ShippingInfo.Province,
			City:          order.ShippingInfo.City,
			District:      order.ShippingInfo.District,
			Address:       order.ShippingInfo.Address,
			ZipCode:       order.ShippingInfo.ZipCode,
		}
	}

	return &v1.OrderDetailRes{
		Id:             order.Id,
		UserId:         order.UserId,
		Items:          items,
		ShippingInfo:   shippingInfo,
		PaymentInfo:    paymentInfo,
		Shipping:       shipping,
		Subtotal:       order.Subtotal,
		ShippingFee:    order.ShippingFee,
		DiscountAmount: order.DiscountAmount,
		CouponAmount:   order.CouponAmount,
		TotalAmount:    order.TotalAmount,
		PaidAmount:     order.PaidAmount,
		Status:         order.Status,
		PaymentStatus:  order.PaymentStatus,
		ShippingStatus: order.ShippingStatus,
		CreatedAt:      order.CreatedAt,
		UpdatedAt:      order.UpdatedAt,
		PaidAt:         order.PaidAt,
		ShippedAt:      order.ShippedAt,
		DeliveredAt:    order.DeliveredAt,
		CompletedAt:    order.CompletedAt,
		CancelledAt:    order.CancelledAt,
		Remark:         order.Remark,
		CancelReason:   order.CancelReason,
		CanCancel:      order.CanCancel,
		CanPay:         order.CanPay,
		CanConfirm:     order.CanConfirm,
	}
}
