// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// CartItem is the golang structure for table cart_item.
type CartItem struct {
	Id            uint64    `json:"id"            orm:"id"             description:"购物车商品ID"`       // 购物车商品ID
	CartId        uint64    `json:"cartId"        orm:"cart_id"        description:"购物车ID"`         // 购物车ID
	ProductId     uint64    `json:"productId"     orm:"product_id"     description:"产品ID"`          // 产品ID
	SkuId         uint64    `json:"skuId"         orm:"sku_id"         description:"SKU ID"`        // SKU ID
	Quantity      int       `json:"quantity"      orm:"quantity"       description:"数量"`            // 数量
	UnitPrice     float64   `json:"unitPrice"     orm:"unit_price"     description:"单价"`            // 单价
	TotalPrice    float64   `json:"totalPrice"    orm:"total_price"    description:"小计"`            // 小计
	SpecSelection string    `json:"specSelection" orm:"spec_selection" description:"选择的规格(JSON格式)"` // 选择的规格(JSON格式)
	AddedAt       time.Time `json:"addedAt"       orm:"added_at"       description:"添加时间"`          // 添加时间
	UpdatedAt     time.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`          // 更新时间
	DeletedAt     time.Time `json:"deletedAt"     orm:"deleted_at"     description:"删除时间"`          // 删除时间
}
