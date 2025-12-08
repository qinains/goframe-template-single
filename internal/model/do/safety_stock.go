// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// SafetyStock is the golang structure of table safety_stock for DAO operations like Where/Data.
type SafetyStock struct {
	g.Meta          `orm:"table:safety_stock, do:true"`
	Id              any // 安全库存ID
	ProductId       any // 商品ID
	SkuId           any // SKU ID
	WarehouseId     any // 仓库ID
	Method          any // 计算方法(fixed,percentage,statistical,min_max,service_level,demand)
	MinLevel        any // 最低库存
	MaxLevel        any // 最高库存
	CurrentStock    any // 当前库存
	ReorderPoint    any // 再订货点
	ReorderQuantity any // 再订货量
	LeadAt          any // 前置时间
	ServiceLevel    any // 服务水平
	SafetyFactor    any // 安全系数
	DemandForecast  any // 需求预测
	IsActive        any // 是否启用
	Description     any // 描述
	LastOptimizedAt any // 最后优化时间
	CreatedAt       any // 创建时间
	UpdatedAt       any // 更新时间
	DeletedAt       any // 删除时间
}
