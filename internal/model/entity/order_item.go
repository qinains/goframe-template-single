// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// OrderItem is the golang structure for table order_item.
type OrderItem struct {
	Id           uint64    `json:"id"           orm:"id"            description:"订单商品ID"`       // 订单商品ID
	OrderId      uint64    `json:"orderId"      orm:"order_id"      description:"订单ID"`         // 订单ID
	ProductId    uint64    `json:"productId"    orm:"product_id"    description:"产品ID"`         // 产品ID
	SkuId        uint64    `json:"skuId"        orm:"sku_id"        description:"SKU ID"`       // SKU ID
	ProductName  string    `json:"productName"  orm:"product_name"  description:"商品名称"`         // 商品名称
	ProductImage string    `json:"productImage" orm:"product_image" description:"商品图片"`         // 商品图片
	SpecInfo     string    `json:"specInfo"     orm:"spec_info"     description:"规格信息(JSON格式)"` // 规格信息(JSON格式)
	Quantity     int       `json:"quantity"     orm:"quantity"      description:"购买数量"`         // 购买数量
	UnitPrice    float64   `json:"unitPrice"    orm:"unit_price"    description:"单价"`           // 单价
	TotalPrice   float64   `json:"totalPrice"   orm:"total_price"   description:"小计"`           // 小计
	CreatedAt    time.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`         // 创建时间
	UpdatedAt    time.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`         // 更新时间
	DeletedAt    time.Time `json:"deletedAt"    orm:"deleted_at"    description:"删除时间"`         // 删除时间
}
