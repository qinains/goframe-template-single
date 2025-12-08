// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ProductSpecValue is the golang structure for table product_spec_value.
type ProductSpecValue struct {
	Id              uint64    `json:"id"              orm:"id"               description:"规格值ID"`               // 规格值ID
	SpecId          uint64    `json:"specId"          orm:"spec_id"          description:"规格ID"`                // 规格ID
	Value           string    `json:"value"           orm:"value"            description:"规格值"`                 // 规格值
	DisplayValue    string    `json:"displayValue"    orm:"display_value"    description:"显示值"`                 // 显示值
	ImageUrl        string    `json:"imageUrl"        orm:"image_url"        description:"图片URL(当规格类型为image时)"` // 图片URL(当规格类型为image时)
	PriceAdjustment float64   `json:"priceAdjustment" orm:"price_adjustment" description:"价格调整"`                // 价格调整
	StockAdjustment int       `json:"stockAdjustment" orm:"stock_adjustment" description:"库存调整"`                // 库存调整
	SortOrder       int       `json:"sortOrder"       orm:"sort_order"       description:"排序"`                  // 排序
	Status          int       `json:"status"          orm:"status"           description:"状态:80=启用,20=禁用"`      // 状态:80=启用,20=禁用
	CreatedAt       time.Time `json:"createdAt"       orm:"created_at"       description:"创建时间"`                // 创建时间
	UpdatedAt       time.Time `json:"updatedAt"       orm:"updated_at"       description:"更新时间"`                // 更新时间
	DeletedAt       time.Time `json:"deletedAt"       orm:"deleted_at"       description:"删除时间"`                // 删除时间
}
