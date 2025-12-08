// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Coupon is the golang structure of table coupon for DAO operations like Where/Data.
type Coupon struct {
	g.Meta               `orm:"table:coupon, do:true"`
	Id                   any // 优惠券ID
	Code                 any // 优惠券代码
	Name                 any // 优惠券名称
	Description          any // 优惠券描述
	Type                 any // 优惠券类型:discount=折扣券,cash=现金券,shipping=运费券
	DiscountType         any // 折扣类型:percentage=百分比,fixed=固定金额
	DiscountValue        any // 折扣值
	MinAmount            any // 最低消费金额
	MaxDiscount          any // 最大折扣金额
	UsageLimit           any // 使用次数限制
	UserLimit            any // 每用户使用次数限制
	ApplicableProducts   any // 适用商品ID列表(JSON数组)
	ApplicableCategories any // 适用分类ID列表(JSON数组)
	ExcludeProducts      any // 排除商品ID列表(JSON数组)
	ValidFrom            any // 有效期开始时间
	ValidTo              any // 有效期结束时间
	Status               any // 状态:10=激活,20=已过期,30=禁用
	UsedCount            any // 已使用次数
	CreatedAt            any // 创建时间
	UpdatedAt            any // 更新时间
	DeletedAt            any // 删除时间
}
