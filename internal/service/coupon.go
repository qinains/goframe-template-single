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
	ICoupon interface {
		// GetUserCoupons 获取用户优惠券列表
		GetUserCoupons(ctx context.Context, in *model.GetUserCouponsInput) (*model.GetUserCouponsOutput, error)
		// DistributeCoupon 发放优惠券
		DistributeCoupon(ctx context.Context, in *model.CouponDistributeInput) (*model.CouponDistributeOutput, error)
		// ValidateCouponUsage 验证优惠券使用
		ValidateCouponUsage(ctx context.Context, in *model.CouponValidateInput) (*model.CouponValidateOutput, error)
		// UseCoupon 使用优惠券
		UseCoupon(ctx context.Context, in *model.CouponUseInput) (*model.CouponUseOutput, error)
		// BatchExpireCoupons 批量处理过期优惠券
		BatchExpireCoupons(ctx context.Context) error
		// GetCouponUsageStatistics 获取优惠券使用统计
		GetCouponUsageStatistics(ctx context.Context, couponId uint64) (*model.CouponUsageStatisticsOutput, error)
		// CreateCoupon 创建优惠券
		CreateCoupon(ctx context.Context, in *model.CreateCouponInput) (*model.CreateCouponOutput, error)
		// UpdateCoupon 更新优惠券
		UpdateCoupon(ctx context.Context, in *model.UpdateCouponInput) (*model.UpdateCouponOutput, error)
		// DeleteCoupon 删除优惠券
		DeleteCoupon(ctx context.Context, in *model.DeleteCouponInput) (*model.DeleteCouponOutput, error)
	}
)

var (
	localCoupon ICoupon
)

func Coupon() ICoupon {
	if localCoupon == nil {
		panic("implement not found for interface ICoupon, forgot register?")
	}
	return localCoupon
}

func RegisterCoupon(i ICoupon) {
	localCoupon = i
}
