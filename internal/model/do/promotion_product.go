// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// PromotionProduct is the golang structure of table promotion_product for DAO operations like Where/Data.
type PromotionProduct struct {
	g.Meta            `orm:"table:promotion_product, do:true"`
	Id                any // 促销商品关联ID
	PromotionId       any // 促销活动ID
	ProductId         any // 商品ID
	SkuId             any // SKU ID (0表示适用于该商品所有SKU)
	DiscountType      any // 折扣类型(percentage,fixed_amount,price)
	DiscountValue     any // 折扣值
	MaxDiscountAmount any // 最大折扣金额
	StockLimit        any // 库存限制
	UserLimit         any // 用户购买限制
	IsActive          any // 是否启用
	CreatedAt         any // 创建时间
	UpdatedAt         any // 更新时间
	DeletedAt         any // 删除时间
}
