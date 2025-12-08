// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// InventoryAlert is the golang structure of table inventory_alert for DAO operations like Where/Data.
type InventoryAlert struct {
	g.Meta             `orm:"table:inventory_alert, do:true"`
	Id                 any // 预警ID
	Name               any // 预警名称
	Type               any // 预警类型(low_stock,over_stock,expiry_stock,abnormal,safety_stock)
	Level              any // 预警级别(info,warning,error,critical)
	ProductId          any // 商品ID
	SkuId              any // SKU ID
	WarehouseId        any // 仓库ID
	TriggerCondition   any // 触发条件(less_than,less_equal,greater_than,greater_equal,equal)
	ThresholdValue     any // 阈值
	NotificationMethod any // 通知方式(JSON数组)
	IsActive           any // 是否启用
	Status             any // 状态:80=启用,20=禁用,30=待处理,40=已解决,50=已忽略
	LastTriggeredAt    any // 最后触发时间
	TriggerCount       any // 触发次数
	Description        any // 预警描述
	CreatedBy          any // 创建人ID
	UpdatedBy          any // 更新人ID
	IsDeleted          any // 是否删除
	DeletedBy          any // 删除人ID
	DeletedAt          any // 删除时间
	CreatedAt          any // 创建时间
	UpdatedAt          any // 更新时间
}
