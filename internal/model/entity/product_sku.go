// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ProductSku is the golang structure for table product_sku.
type ProductSku struct {
	Id              uint64    `json:"id"              orm:"id"               description:"SKU ID"`         // SKU ID
	ProductId       uint64    `json:"productId"       orm:"product_id"       description:"产品ID"`           // 产品ID
	SkuCode         string    `json:"skuCode"         orm:"sku_code"         description:"SKU编码"`          // SKU编码
	SpecCombination string    `json:"specCombination" orm:"spec_combination" description:"规格组合(JSON格式)"`   // 规格组合(JSON格式)
	Name            string    `json:"name"            orm:"name"             description:"SKU名称"`          // SKU名称
	Price           float64   `json:"price"           orm:"price"            description:"SKU价格"`          // SKU价格
	OriginalPrice   float64   `json:"originalPrice"   orm:"original_price"   description:"SKU原价"`          // SKU原价
	StockQuantity   int       `json:"stockQuantity"   orm:"stock_quantity"   description:"SKU库存"`          // SKU库存
	ImageUrl        string    `json:"imageUrl"        orm:"image_url"        description:"SKU主图"`          // SKU主图
	Weight          float64   `json:"weight"          orm:"weight"           description:"重量(kg)"`         // 重量(kg)
	Status          int       `json:"status"          orm:"status"           description:"状态:80=启用,20=禁用"` // 状态:80=启用,20=禁用
	CreatedAt       time.Time `json:"createdAt"       orm:"created_at"       description:"创建时间"`           // 创建时间
	UpdatedAt       time.Time `json:"updatedAt"       orm:"updated_at"       description:"更新时间"`           // 更新时间
	DeletedAt       time.Time `json:"deletedAt"       orm:"deleted_at"       description:"删除时间"`           // 删除时间
}
