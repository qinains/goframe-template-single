// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpecValue is the golang structure of table product_spec_value for DAO operations like Where/Data.
type ProductSpecValue struct {
	g.Meta          `orm:"table:product_spec_value, do:true"`
	Id              any // 规格值ID
	SpecId          any // 规格ID
	Value           any // 规格值
	DisplayValue    any // 显示值
	ImageUrl        any // 图片URL(当规格类型为image时)
	PriceAdjustment any // 价格调整
	StockAdjustment any // 库存调整
	SortOrder       any // 排序
	Status          any // 状态:80=启用,20=禁用
	CreatedAt       any // 创建时间
	UpdatedAt       any // 更新时间
	DeletedAt       any // 删除时间
}
