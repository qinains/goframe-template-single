// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// InventoryAnalysis is the golang structure of table inventory_analysis for DAO operations like Where/Data.
type InventoryAnalysis struct {
	g.Meta      `orm:"table:inventory_analysis, do:true"`
	Id          any // 分析ID
	Name        any // 分析名称
	Type        any // 分析周期(daily,weekly,monthly,quarterly,yearly)
	Status      any // 状态:10=待处理,20=运行中,80=已完成,99=失败
	StartAt     any // 开始时间
	EndAt       any // 结束时间
	ProductId   any // 商品ID
	CategoryId  any // 分类ID
	WarehouseId any // 仓库ID
	SupplierId  any // 供应商ID
	Metrics     any // 分析指标
	Parameters  any // 分析参数
	ResultData  any // 分析结果
	Progress    any // 分析进度
	Description any // 分析描述
	CreatedAt   any // 创建时间
	UpdatedAt   any // 更新时间
	DeletedAt   any // 删除时间
}
