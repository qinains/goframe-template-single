// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// SafetyStock is the golang structure for table safety_stock.
type SafetyStock struct {
	Id              uint64    `json:"id"              orm:"id"                description:"安全库存ID"`                                                          // 安全库存ID
	ProductId       uint64    `json:"productId"       orm:"product_id"        description:"商品ID"`                                                            // 商品ID
	SkuId           uint64    `json:"skuId"           orm:"sku_id"            description:"SKU ID"`                                                          // SKU ID
	WarehouseId     uint64    `json:"warehouseId"     orm:"warehouse_id"      description:"仓库ID"`                                                            // 仓库ID
	Method          string    `json:"method"          orm:"method"            description:"计算方法(fixed,percentage,statistical,min_max,service_level,demand)"` // 计算方法(fixed,percentage,statistical,min_max,service_level,demand)
	MinLevel        int       `json:"minLevel"        orm:"min_level"         description:"最低库存"`                                                            // 最低库存
	MaxLevel        int       `json:"maxLevel"        orm:"max_level"         description:"最高库存"`                                                            // 最高库存
	CurrentStock    int       `json:"currentStock"    orm:"current_stock"     description:"当前库存"`                                                            // 当前库存
	ReorderPoint    int       `json:"reorderPoint"    orm:"reorder_point"     description:"再订货点"`                                                            // 再订货点
	ReorderQuantity int       `json:"reorderQuantity" orm:"reorder_quantity"  description:"再订货量"`                                                            // 再订货量
	LeadAt          int       `json:"leadAt"          orm:"lead_at"           description:"前置时间"`                                                            // 前置时间
	ServiceLevel    float64   `json:"serviceLevel"    orm:"service_level"     description:"服务水平"`                                                            // 服务水平
	SafetyFactor    float64   `json:"safetyFactor"    orm:"safety_factor"     description:"安全系数"`                                                            // 安全系数
	DemandForecast  string    `json:"demandForecast"  orm:"demand_forecast"   description:"需求预测"`                                                            // 需求预测
	IsActive        int       `json:"isActive"        orm:"is_active"         description:"是否启用"`                                                            // 是否启用
	Description     string    `json:"description"     orm:"description"       description:"描述"`                                                              // 描述
	LastOptimizedAt time.Time `json:"lastOptimizedAt" orm:"last_optimized_at" description:"最后优化时间"`                                                          // 最后优化时间
	CreatedAt       time.Time `json:"createdAt"       orm:"created_at"        description:"创建时间"`                                                            // 创建时间
	UpdatedAt       time.Time `json:"updatedAt"       orm:"updated_at"        description:"更新时间"`                                                            // 更新时间
	DeletedAt       time.Time `json:"deletedAt"       orm:"deleted_at"        description:"删除时间"`                                                            // 删除时间
}
