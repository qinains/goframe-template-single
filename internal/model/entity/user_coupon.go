// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// UserCoupon is the golang structure for table user_coupon.
type UserCoupon struct {
	Id        uint64    `json:"id"        orm:"id"         description:"用户优惠券ID"`                // 用户优惠券ID
	UserId    uint64    `json:"userId"    orm:"user_id"    description:"用户ID"`                   // 用户ID
	CouponId  uint64    `json:"couponId"  orm:"coupon_id"  description:"优惠券ID"`                  // 优惠券ID
	OrderId   uint64    `json:"orderId"   orm:"order_id"   description:"使用的订单ID"`                // 使用的订单ID
	Status    int       `json:"status"    orm:"status"     description:"状态:10=可用,20=已使用,30=已过期"` // 状态:10=可用,20=已使用,30=已过期
	UsedAt    time.Time `json:"usedAt"    orm:"used_at"    description:"使用时间"`                   // 使用时间
	ExpiresAt time.Time `json:"expiresAt" orm:"expires_at" description:"过期时间"`                   // 过期时间
	CreatedAt time.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                   // 创建时间
	UpdatedAt time.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                   // 更新时间
	DeletedAt time.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`                   // 删除时间
}
