// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// StockMovement is the golang structure of table stock_movement for DAO operations like Where/Data.
type StockMovement struct {
	g.Meta        `orm:"table:stock_movement, do:true"`
	Id            any // 记录ID
	ProductId     any // 商品ID
	SkuId         any // SKU ID
	WarehouseId   any // 仓库ID
	ChangeType    any // 变动类型(in,out,adjust,transfer,damage,expired,return)
	Quantity      any // 变动数量(正数为入库，负数为出库)
	BeforeStock   any // 变动前库存
	AfterStock    any // 变动后库存
	Reason        any // 变动原因
	ReferenceId   any // 关联ID(订单ID、补货ID等)
	ReferenceType any // 关联类型(order,replenishment,adjust等)
	OperatorId    any // 操作人ID
	Remark        any // 备注
	OperateAt     any // 操作时间
	CreatedAt     any // 创建时间
	DeletedAt     any // 删除时间
}
