// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"goframe-template-single/internal/model"
)

type (
	IOrderSimple interface {
		// Create 创建订单
		Create(ctx context.Context, in *model.OrderCreateInput) (*model.OrderOutput, error)
		// Get 获取订单详情
		Get(ctx context.Context, in *model.OrderGetInput) (*model.OrderOutput, error)
		// List 获取订单列表
		List(ctx context.Context, in *model.OrderListInput) (*model.OrderListOutput, error)
		// Calculate 订单金额计算
		Calculate(ctx context.Context, in *model.OrderCalculateInput) (*model.OrderCalculateOutput, error)
		// 其他方法的简化实现
		Update(ctx context.Context, in *model.OrderUpdateInput) (*model.OrderOutput, error)
		Cancel(ctx context.Context, in *model.OrderCancelInput) error
		Confirm(ctx context.Context, in *model.OrderConfirmInput) error
		UpdateStatus(ctx context.Context, in *model.OrderStatusUpdateInput) error
		GetStatistics(ctx context.Context, in *model.OrderStatisticsInput) (*model.OrderStatisticsOutput, error)
	}
)

var (
	localOrderSimple IOrderSimple
)

func OrderSimple() IOrderSimple {
	if localOrderSimple == nil {
		panic("implement not found for interface IOrderSimple, forgot register?")
	}
	return localOrderSimple
}

func RegisterOrderSimple(i IOrderSimple) {
	localOrderSimple = i
}
