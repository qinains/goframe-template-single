// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// GroupBuy is the golang structure of table group_buy for DAO operations like Where/Data.
type GroupBuy struct {
	g.Meta        `orm:"table:group_buy, do:true"`
	Id            any // 拼团活动ID
	PromotionId   any // 促销活动ID
	ProductId     any // 商品ID
	SkuId         any // SKU ID
	OriginalPrice any // 原价
	GroupPrice    any // 拼团价
	RequiredCount any // 所需人数
	CurrentCount  any // 当前人数
	MaxGroups     any // 最大成团数
	StartAt       any // 开始时间
	EndAt         any // 结束时间
	Status        any // 状态:10=草稿,20=进行中,30=已结束
	CreatedAt     any // 创建时间
	UpdatedAt     any // 更新时间
	DeletedAt     any // 删除时间
}
