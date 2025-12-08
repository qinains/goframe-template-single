// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package order

import (
	"context"

	"goframe-template-single/api/order/v1"
)

type IOrderV1 interface {
	CreateOrder(ctx context.Context, req *v1.CreateOrderReq) (res *v1.CreateOrderRes, err error)
	GetOrder(ctx context.Context, req *v1.GetOrderReq) (res *v1.GetOrderRes, err error)
	ListOrder(ctx context.Context, req *v1.ListOrderReq) (res *v1.ListOrderRes, err error)
	UpdateOrder(ctx context.Context, req *v1.UpdateOrderReq) (res *v1.UpdateOrderRes, err error)
	CancelOrder(ctx context.Context, req *v1.CancelOrderReq) (res *v1.CancelOrderRes, err error)
	ConfirmOrder(ctx context.Context, req *v1.ConfirmOrderReq) (res *v1.ConfirmOrderRes, err error)
	CalculateOrder(ctx context.Context, req *v1.CalculateOrderReq) (res *v1.CalculateOrderRes, err error)
	UpdateOrderStatus(ctx context.Context, req *v1.UpdateOrderStatusReq) (res *v1.UpdateOrderStatusRes, err error)
	OrderStatistics(ctx context.Context, req *v1.OrderStatisticsReq) (res *v1.OrderStatisticsRes, err error)
}
