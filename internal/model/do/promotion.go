// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Promotion is the golang structure of table promotion for DAO operations like Where/Data.
type Promotion struct {
	g.Meta      `orm:"table:promotion, do:true"`
	Id          any // 促销活动ID
	Name        any // 促销活动名称
	Type        any // 促销类型(discount,flash_sale,bargain,group_buy,gift,coupon)
	Status      any // 状态:10=草稿,20=启用,30=暂停,40=过期,99=取消
	Description any // 促销描述
	StartAt     any // 开始时间
	EndAt       any // 结束时间
	Priority    any // 优先级
	IsActive    any // 是否启用
	Config      any // 促销配置(JSON)
	CreatedAt   any // 创建时间
	UpdatedAt   any // 更新时间
	DeletedAt   any // 删除时间
}
