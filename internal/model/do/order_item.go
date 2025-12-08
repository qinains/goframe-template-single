// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderItem is the golang structure of table order_item for DAO operations like Where/Data.
type OrderItem struct {
	g.Meta       `orm:"table:order_item, do:true"`
	Id           any // 订单商品ID
	OrderId      any // 订单ID
	ProductId    any // 产品ID
	SkuId        any // SKU ID
	ProductName  any // 商品名称
	ProductImage any // 商品图片
	SpecInfo     any // 规格信息(JSON格式)
	Quantity     any // 购买数量
	UnitPrice    any // 单价
	TotalPrice   any // 小计
	CreatedAt    any // 创建时间
	UpdatedAt    any // 更新时间
	DeletedAt    any // 删除时间
}
