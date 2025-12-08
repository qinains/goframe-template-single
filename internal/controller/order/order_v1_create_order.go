package order

import (
	"context"

	"goframe-template-single/api/order/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// CreateOrder 创建订单请求
func (c *ControllerV1) CreateOrder(ctx context.Context, req *v1.CreateOrderReq) (res *v1.CreateOrderRes, err error) {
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

	// 提取商品ID列表
	itemIds := make([]uint64, 0, len(items))
	for _, item := range items {
		itemIds = append(itemIds, item.ProductId)
	}

	createInput := &model.OrderCreateInput{
		UserId:        req.UserId,
		ItemIds:       itemIds,
		ShippingInfo:  shippingInfo,
		PaymentMethod: req.PaymentMethod,
		CouponCode:    req.CouponCode,
		Remark:        req.Remark,
	}

	// 调用业务层创建订单
	orderId, err := service.OrderSimple().Create(ctx, createInput)
	if err != nil {
		return nil, err
	}

	return &v1.CreateOrderRes{
		OrderId: orderId.Id,
	}, nil
}
