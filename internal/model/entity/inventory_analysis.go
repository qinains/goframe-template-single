// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// InventoryAnalysis is the golang structure for table inventory_analysis.
type InventoryAnalysis struct {
	Id          uint64    `json:"id"          orm:"id"           description:"分析ID"`                                        // 分析ID
	Name        string    `json:"name"        orm:"name"         description:"分析名称"`                                        // 分析名称
	Type        string    `json:"type"        orm:"type"         description:"分析周期(daily,weekly,monthly,quarterly,yearly)"` // 分析周期(daily,weekly,monthly,quarterly,yearly)
	Status      int       `json:"status"      orm:"status"       description:"状态:10=待处理,20=运行中,80=已完成,99=失败"`               // 状态:10=待处理,20=运行中,80=已完成,99=失败
	StartAt     time.Time `json:"startAt"     orm:"start_at"     description:"开始时间"`                                        // 开始时间
	EndAt       time.Time `json:"endAt"       orm:"end_at"       description:"结束时间"`                                        // 结束时间
	ProductId   uint64    `json:"productId"   orm:"product_id"   description:"商品ID"`                                        // 商品ID
	CategoryId  uint64    `json:"categoryId"  orm:"category_id"  description:"分类ID"`                                        // 分类ID
	WarehouseId uint64    `json:"warehouseId" orm:"warehouse_id" description:"仓库ID"`                                        // 仓库ID
	SupplierId  uint64    `json:"supplierId"  orm:"supplier_id"  description:"供应商ID"`                                       // 供应商ID
	Metrics     string    `json:"metrics"     orm:"metrics"      description:"分析指标"`                                        // 分析指标
	Parameters  string    `json:"parameters"  orm:"parameters"   description:"分析参数"`                                        // 分析参数
	ResultData  string    `json:"resultData"  orm:"result_data"  description:"分析结果"`                                        // 分析结果
	Progress    float64   `json:"progress"    orm:"progress"     description:"分析进度"`                                        // 分析进度
	Description string    `json:"description" orm:"description"  description:"分析描述"`                                        // 分析描述
	CreatedAt   time.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`                                        // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`                                        // 更新时间
	DeletedAt   time.Time `json:"deletedAt"   orm:"deleted_at"   description:"删除时间"`                                        // 删除时间
}
