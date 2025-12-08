// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Replenishment is the golang structure for table replenishment.
type Replenishment struct {
	Id                uint64    `json:"id"                orm:"id"                 description:"补货记录ID"`                                        // 补货记录ID
	ProductId         uint64    `json:"productId"         orm:"product_id"         description:"商品ID"`                                          // 商品ID
	SkuId             uint64    `json:"skuId"             orm:"sku_id"             description:"SKU ID"`                                        // SKU ID
	WarehouseId       uint64    `json:"warehouseId"       orm:"warehouse_id"       description:"仓库ID"`                                          // 仓库ID
	ReplenishmentType string    `json:"replenishmentType" orm:"replenishment_type" description:"补货策略(manual,auto,scheduled,predictive,vendor)"` // 补货策略(manual,auto,scheduled,predictive,vendor)
	Quantity          int       `json:"quantity"          orm:"quantity"           description:"补货数量"`                                          // 补货数量
	ReceivedQuantity  int       `json:"receivedQuantity"  orm:"received_quantity"  description:"实际收货数量"`                                        // 实际收货数量
	SupplierId        uint64    `json:"supplierId"        orm:"supplier_id"        description:"供应商ID"`                                         // 供应商ID
	EstimatedCost     float64   `json:"estimatedCost"     orm:"estimated_cost"     description:"预估成本"`                                          // 预估成本
	ActualCost        float64   `json:"actualCost"        orm:"actual_cost"        description:"实际成本"`                                          // 实际成本
	Priority          int       `json:"priority"          orm:"priority"           description:"优先级(1-10)"`                                     // 优先级(1-10)
	Status            int       `json:"status"            orm:"status"             description:"状态:10=待处理,20=已批准,30=已订购,40=已发货,50=已送达,99=已取消"`  // 状态:10=待处理,20=已批准,30=已订购,40=已发货,50=已送达,99=已取消
	ExpectedDate      time.Time `json:"expectedDate"      orm:"expected_date"      description:"预计到货日期"`                                        // 预计到货日期
	ActualDate        time.Time `json:"actualDate"        orm:"actual_date"        description:"实际到货日期"`                                        // 实际到货日期
	LeadAt            int       `json:"leadAt"            orm:"lead_at"            description:"前置时间(天)"`                                       // 前置时间(天)
	Reason            string    `json:"reason"            orm:"reason"             description:"补货原因"`                                          // 补货原因
	InternalRemark    string    `json:"internalRemark"    orm:"internal_remark"    description:"内部备注"`                                          // 内部备注
	ExternalRemark    string    `json:"externalRemark"    orm:"external_remark"    description:"外部备注"`                                          // 外部备注
	CreatedAt         time.Time `json:"createdAt"         orm:"created_at"         description:"创建时间"`                                          // 创建时间
	UpdatedAt         time.Time `json:"updatedAt"         orm:"updated_at"         description:"更新时间"`                                          // 更新时间
	DeletedAt         time.Time `json:"deletedAt"         orm:"deleted_at"         description:"删除时间"`                                          // 删除时间
}
