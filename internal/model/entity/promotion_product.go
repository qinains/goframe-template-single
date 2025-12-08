// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// PromotionProduct is the golang structure for table promotion_product.
type PromotionProduct struct {
	Id                uint64    `json:"id"                orm:"id"                  description:"促销商品关联ID"`                            // 促销商品关联ID
	PromotionId       uint64    `json:"promotionId"       orm:"promotion_id"        description:"促销活动ID"`                              // 促销活动ID
	ProductId         uint64    `json:"productId"         orm:"product_id"          description:"商品ID"`                                // 商品ID
	SkuId             uint64    `json:"skuId"             orm:"sku_id"              description:"SKU ID (0表示适用于该商品所有SKU)"`             // SKU ID (0表示适用于该商品所有SKU)
	DiscountType      string    `json:"discountType"      orm:"discount_type"       description:"折扣类型(percentage,fixed_amount,price)"` // 折扣类型(percentage,fixed_amount,price)
	DiscountValue     float64   `json:"discountValue"     orm:"discount_value"      description:"折扣值"`                                 // 折扣值
	MaxDiscountAmount float64   `json:"maxDiscountAmount" orm:"max_discount_amount" description:"最大折扣金额"`                              // 最大折扣金额
	StockLimit        int       `json:"stockLimit"        orm:"stock_limit"         description:"库存限制"`                                // 库存限制
	UserLimit         int       `json:"userLimit"         orm:"user_limit"          description:"用户购买限制"`                              // 用户购买限制
	IsActive          int       `json:"isActive"          orm:"is_active"           description:"是否启用"`                                // 是否启用
	CreatedAt         time.Time `json:"createdAt"         orm:"created_at"          description:"创建时间"`                                // 创建时间
	UpdatedAt         time.Time `json:"updatedAt"         orm:"updated_at"          description:"更新时间"`                                // 更新时间
	DeletedAt         time.Time `json:"deletedAt"         orm:"deleted_at"          description:"删除时间"`                                // 删除时间
}
