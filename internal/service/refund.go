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
	IRefund interface {
		// CreateRefundRequest 创建退款申请
		CreateRefundRequest(ctx context.Context, in *model.CreateRefundRequestInput) (*model.RefundRequestOutput, error)
		// ProcessRefundRequest 处理退款申请
		ProcessRefundRequest(ctx context.Context, in *model.ProcessRefundRequestInput) error
		// CreateRefund 创建退款记录
		CreateRefund(ctx context.Context, in *model.CreateRefundInput) (*model.RefundOutput, error)
		// GetRefundRequestList 获取退款申请列表
		GetRefundRequestList(ctx context.Context, in *model.GetRefundRequestListInput) (*model.RefundRequestListOutput, error)
		// GetRefundRequestDetail 获取退款申请详情
		GetRefundRequestDetail(ctx context.Context, refundRequestId uint64) (*model.RefundRequestDetailOutput, error)
	}
)

var (
	localRefund IRefund
)

func Refund() IRefund {
	if localRefund == nil {
		panic("implement not found for interface IRefund, forgot register?")
	}
	return localRefund
}

func RegisterRefund(i IRefund) {
	localRefund = i
}
