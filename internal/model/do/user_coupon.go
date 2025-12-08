// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserCoupon is the golang structure of table user_coupon for DAO operations like Where/Data.
type UserCoupon struct {
	g.Meta    `orm:"table:user_coupon, do:true"`
	Id        any // 用户优惠券ID
	UserId    any // 用户ID
	CouponId  any // 优惠券ID
	OrderId   any // 使用的订单ID
	Status    any // 状态:10=可用,20=已使用,30=已过期
	UsedAt    any // 使用时间
	ExpiresAt any // 过期时间
	CreatedAt any // 创建时间
	UpdatedAt any // 更新时间
	DeletedAt any // 删除时间
}
