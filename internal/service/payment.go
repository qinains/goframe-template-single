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
	IPayment interface {
		// Create 创建支付
		Create(ctx context.Context, in *model.PaymentCreateInput) (out *model.PaymentCreateOutput, err error)
		// Query 查询支付
		Query(ctx context.Context, in *model.PaymentQueryInput) (out *model.PaymentQueryOutput, err error)
		// ProcessCallback 处理支付回调
		ProcessCallback(ctx context.Context, in *model.PaymentCallbackInput) (out *model.PaymentCallbackOutput, err error)
		// CreateRefund 创建退款
		CreateRefund(ctx context.Context, in *model.RefundCreateInput) (out *model.RefundCreateOutput, err error)
		// QueryRefund 查询退款
		QueryRefund(ctx context.Context, in *model.RefundQueryInput) (out *model.RefundQueryOutput, err error)
		// GetPaymentMethods 获取支付方式列表
		GetPaymentMethods(ctx context.Context) (out *model.PaymentMethodsOutput, err error)
		// Retry 重试支付
		Retry(ctx context.Context, in *model.PaymentRetryInput) (out *model.PaymentRetryOutput, err error)
		// GetStatus 获取支付状态
		GetStatus(ctx context.Context, in *model.PaymentStatusInput) (out *model.PaymentStatusOutput, err error)
	}
)

var (
	localPayment IPayment
)

func Payment() IPayment {
	if localPayment == nil {
		panic("implement not found for interface IPayment, forgot register?")
	}
	return localPayment
}

func RegisterPayment(i IPayment) {
	localPayment = i
}
