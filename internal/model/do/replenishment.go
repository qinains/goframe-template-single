// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Replenishment is the golang structure of table replenishment for DAO operations like Where/Data.
type Replenishment struct {
	g.Meta            `orm:"table:replenishment, do:true"`
	Id                any // 补货记录ID
	ProductId         any // 商品ID
	SkuId             any // SKU ID
	WarehouseId       any // 仓库ID
	ReplenishmentType any // 补货策略(manual,auto,scheduled,predictive,vendor)
	Quantity          any // 补货数量
	ReceivedQuantity  any // 实际收货数量
	SupplierId        any // 供应商ID
	EstimatedCost     any // 预估成本
	ActualCost        any // 实际成本
	Priority          any // 优先级(1-10)
	Status            any // 状态:10=待处理,20=已批准,30=已订购,40=已发货,50=已送达,99=已取消
	ExpectedDate      any // 预计到货日期
	ActualDate        any // 实际到货日期
	LeadAt            any // 前置时间(天)
	Reason            any // 补货原因
	InternalRemark    any // 内部备注
	ExternalRemark    any // 外部备注
	CreatedAt         any // 创建时间
	UpdatedAt         any // 更新时间
	DeletedAt         any // 删除时间
}
