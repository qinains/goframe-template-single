// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSku is the golang structure of table product_sku for DAO operations like Where/Data.
type ProductSku struct {
	g.Meta          `orm:"table:product_sku, do:true"`
	Id              any // SKU ID
	ProductId       any // 产品ID
	SkuCode         any // SKU编码
	SpecCombination any // 规格组合(JSON格式)
	Name            any // SKU名称
	Price           any // SKU价格
	OriginalPrice   any // SKU原价
	StockQuantity   any // SKU库存
	ImageUrl        any // SKU主图
	Weight          any // 重量(kg)
	Status          any // 状态:80=启用,20=禁用
	CreatedAt       any // 创建时间
	UpdatedAt       any // 更新时间
	DeletedAt       any // 删除时间
}
