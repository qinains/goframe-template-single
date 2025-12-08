// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Bargain is the golang structure of table bargain for DAO operations like Where/Data.
type Bargain struct {
	g.Meta          `orm:"table:bargain, do:true"`
	Id              any // 砍价活动ID
	PromotionId     any // 促销活动ID
	ProductId       any // 商品ID
	SkuId           any // SKU ID
	OriginalPrice   any // 原价
	CurrentPrice    any // 当前价格
	BottomPrice     any // 底价
	BargainCount    any // 砍价次数
	MaxBargainCount any // 最大砍价次数
	UserLimit       any // 用户限制
	StartAt         any // 开始时间
	EndAt           any // 结束时间
	Status          any // 状态:10=草稿,20=进行中,30=已结束
	CreatedAt       any // 创建时间
	UpdatedAt       any // 更新时间
	DeletedAt       any // 删除时间
}
