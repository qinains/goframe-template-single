// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// StockMovement is the golang structure for table stock_movement.
type StockMovement struct {
	Id            uint64    `json:"id"            orm:"id"             description:"记录ID"`                                               // 记录ID
	ProductId     uint64    `json:"productId"     orm:"product_id"     description:"商品ID"`                                               // 商品ID
	SkuId         uint64    `json:"skuId"         orm:"sku_id"         description:"SKU ID"`                                             // SKU ID
	WarehouseId   uint64    `json:"warehouseId"   orm:"warehouse_id"   description:"仓库ID"`                                               // 仓库ID
	ChangeType    string    `json:"changeType"    orm:"change_type"    description:"变动类型(in,out,adjust,transfer,damage,expired,return)"` // 变动类型(in,out,adjust,transfer,damage,expired,return)
	Quantity      int       `json:"quantity"      orm:"quantity"       description:"变动数量(正数为入库，负数为出库)"`                                  // 变动数量(正数为入库，负数为出库)
	BeforeStock   int       `json:"beforeStock"   orm:"before_stock"   description:"变动前库存"`                                              // 变动前库存
	AfterStock    int       `json:"afterStock"    orm:"after_stock"    description:"变动后库存"`                                              // 变动后库存
	Reason        string    `json:"reason"        orm:"reason"         description:"变动原因"`                                               // 变动原因
	ReferenceId   uint64    `json:"referenceId"   orm:"reference_id"   description:"关联ID(订单ID、补货ID等)"`                                   // 关联ID(订单ID、补货ID等)
	ReferenceType string    `json:"referenceType" orm:"reference_type" description:"关联类型(order,replenishment,adjust等)"`                  // 关联类型(order,replenishment,adjust等)
	OperatorId    uint64    `json:"operatorId"    orm:"operator_id"    description:"操作人ID"`                                              // 操作人ID
	Remark        string    `json:"remark"        orm:"remark"         description:"备注"`                                                 // 备注
	OperateAt     time.Time `json:"operateAt"     orm:"operate_at"     description:"操作时间"`                                               // 操作时间
	CreatedAt     time.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`                                               // 创建时间
	DeletedAt     time.Time `json:"deletedAt"     orm:"deleted_at"     description:"删除时间"`                                               // 删除时间
}
