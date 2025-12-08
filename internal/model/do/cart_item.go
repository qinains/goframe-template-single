// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// CartItem is the golang structure of table cart_item for DAO operations like Where/Data.
type CartItem struct {
	g.Meta        `orm:"table:cart_item, do:true"`
	Id            any // 购物车商品ID
	CartId        any // 购物车ID
	ProductId     any // 产品ID
	SkuId         any // SKU ID
	Quantity      any // 数量
	UnitPrice     any // 单价
	TotalPrice    any // 小计
	SpecSelection any // 选择的规格(JSON格式)
	AddedAt       any // 添加时间
	UpdatedAt     any // 更新时间
	DeletedAt     any // 删除时间
}
