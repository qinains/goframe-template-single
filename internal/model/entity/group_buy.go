// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// GroupBuy is the golang structure for table group_buy.
type GroupBuy struct {
	Id            uint64    `json:"id"            orm:"id"             description:"拼团活动ID"`                 // 拼团活动ID
	PromotionId   uint64    `json:"promotionId"   orm:"promotion_id"   description:"促销活动ID"`                 // 促销活动ID
	ProductId     uint64    `json:"productId"     orm:"product_id"     description:"商品ID"`                   // 商品ID
	SkuId         uint64    `json:"skuId"         orm:"sku_id"         description:"SKU ID"`                 // SKU ID
	OriginalPrice float64   `json:"originalPrice" orm:"original_price" description:"原价"`                     // 原价
	GroupPrice    float64   `json:"groupPrice"    orm:"group_price"    description:"拼团价"`                    // 拼团价
	RequiredCount int       `json:"requiredCount" orm:"required_count" description:"所需人数"`                   // 所需人数
	CurrentCount  int       `json:"currentCount"  orm:"current_count"  description:"当前人数"`                   // 当前人数
	MaxGroups     int       `json:"maxGroups"     orm:"max_groups"     description:"最大成团数"`                  // 最大成团数
	StartAt       time.Time `json:"startAt"       orm:"start_at"       description:"开始时间"`                   // 开始时间
	EndAt         time.Time `json:"endAt"         orm:"end_at"         description:"结束时间"`                   // 结束时间
	Status        int       `json:"status"        orm:"status"         description:"状态:10=草稿,20=进行中,30=已结束"` // 状态:10=草稿,20=进行中,30=已结束
	CreatedAt     time.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`                   // 创建时间
	UpdatedAt     time.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`                   // 更新时间
	DeletedAt     time.Time `json:"deletedAt"     orm:"deleted_at"     description:"删除时间"`                   // 删除时间
}
