// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Coupon is the golang structure for table coupon.
type Coupon struct {
	Id                   uint64    `json:"id"                   orm:"id"                    description:"优惠券ID"`                                    // 优惠券ID
	Code                 string    `json:"code"                 orm:"code"                  description:"优惠券代码"`                                    // 优惠券代码
	Name                 string    `json:"name"                 orm:"name"                  description:"优惠券名称"`                                    // 优惠券名称
	Description          string    `json:"description"          orm:"description"           description:"优惠券描述"`                                    // 优惠券描述
	Type                 string    `json:"type"                 orm:"type"                  description:"优惠券类型:discount=折扣券,cash=现金券,shipping=运费券"` // 优惠券类型:discount=折扣券,cash=现金券,shipping=运费券
	DiscountType         string    `json:"discountType"         orm:"discount_type"         description:"折扣类型:percentage=百分比,fixed=固定金额"`           // 折扣类型:percentage=百分比,fixed=固定金额
	DiscountValue        float64   `json:"discountValue"        orm:"discount_value"        description:"折扣值"`                                      // 折扣值
	MinAmount            float64   `json:"minAmount"            orm:"min_amount"            description:"最低消费金额"`                                   // 最低消费金额
	MaxDiscount          float64   `json:"maxDiscount"          orm:"max_discount"          description:"最大折扣金额"`                                   // 最大折扣金额
	UsageLimit           int       `json:"usageLimit"           orm:"usage_limit"           description:"使用次数限制"`                                   // 使用次数限制
	UserLimit            int       `json:"userLimit"            orm:"user_limit"            description:"每用户使用次数限制"`                                // 每用户使用次数限制
	ApplicableProducts   string    `json:"applicableProducts"   orm:"applicable_products"   description:"适用商品ID列表(JSON数组)"`                         // 适用商品ID列表(JSON数组)
	ApplicableCategories string    `json:"applicableCategories" orm:"applicable_categories" description:"适用分类ID列表(JSON数组)"`                         // 适用分类ID列表(JSON数组)
	ExcludeProducts      string    `json:"excludeProducts"      orm:"exclude_products"      description:"排除商品ID列表(JSON数组)"`                         // 排除商品ID列表(JSON数组)
	ValidFrom            time.Time `json:"validFrom"            orm:"valid_from"            description:"有效期开始时间"`                                  // 有效期开始时间
	ValidTo              time.Time `json:"validTo"              orm:"valid_to"              description:"有效期结束时间"`                                  // 有效期结束时间
	Status               int       `json:"status"               orm:"status"                description:"状态:10=激活,20=已过期,30=禁用"`                    // 状态:10=激活,20=已过期,30=禁用
	UsedCount            int       `json:"usedCount"            orm:"used_count"            description:"已使用次数"`                                    // 已使用次数
	CreatedAt            time.Time `json:"createdAt"            orm:"created_at"            description:"创建时间"`                                     // 创建时间
	UpdatedAt            time.Time `json:"updatedAt"            orm:"updated_at"            description:"更新时间"`                                     // 更新时间
	DeletedAt            time.Time `json:"deletedAt"            orm:"deleted_at"            description:"删除时间"`                                     // 删除时间
}
