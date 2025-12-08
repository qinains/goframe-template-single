// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Bargain is the golang structure for table bargain.
type Bargain struct {
	Id              uint64    `json:"id"              orm:"id"                description:"砍价活动ID"`                 // 砍价活动ID
	PromotionId     uint64    `json:"promotionId"     orm:"promotion_id"      description:"促销活动ID"`                 // 促销活动ID
	ProductId       uint64    `json:"productId"       orm:"product_id"        description:"商品ID"`                   // 商品ID
	SkuId           uint64    `json:"skuId"           orm:"sku_id"            description:"SKU ID"`                 // SKU ID
	OriginalPrice   float64   `json:"originalPrice"   orm:"original_price"    description:"原价"`                     // 原价
	CurrentPrice    float64   `json:"currentPrice"    orm:"current_price"     description:"当前价格"`                   // 当前价格
	BottomPrice     float64   `json:"bottomPrice"     orm:"bottom_price"      description:"底价"`                     // 底价
	BargainCount    int       `json:"bargainCount"    orm:"bargain_count"     description:"砍价次数"`                   // 砍价次数
	MaxBargainCount int       `json:"maxBargainCount" orm:"max_bargain_count" description:"最大砍价次数"`                 // 最大砍价次数
	UserLimit       int       `json:"userLimit"       orm:"user_limit"        description:"用户限制"`                   // 用户限制
	StartAt         time.Time `json:"startAt"         orm:"start_at"          description:"开始时间"`                   // 开始时间
	EndAt           time.Time `json:"endAt"           orm:"end_at"            description:"结束时间"`                   // 结束时间
	Status          int       `json:"status"          orm:"status"            description:"状态:10=草稿,20=进行中,30=已结束"` // 状态:10=草稿,20=进行中,30=已结束
	CreatedAt       time.Time `json:"createdAt"       orm:"created_at"        description:"创建时间"`                   // 创建时间
	UpdatedAt       time.Time `json:"updatedAt"       orm:"updated_at"        description:"更新时间"`                   // 更新时间
	DeletedAt       time.Time `json:"deletedAt"       orm:"deleted_at"        description:"删除时间"`                   // 删除时间
}
