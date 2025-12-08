// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// InventoryAlertHistory is the golang structure of table inventory_alert_history for DAO operations like Where/Data.
type InventoryAlertHistory struct {
	g.Meta        `orm:"table:inventory_alert_history, do:true"`
	Id            any // 历史ID
	AlertId       any // 预警ID
	AlertName     any // 预警名称
	Type          any // 预警类型
	Level         any // 预警级别
	Status        any // 状态:10=待处理,20=处理中,30=已解决,50=已忽略
	TriggerType   any // 触发类型
	TriggerData   any // 触发数据
	ProductData   any // 产品数据
	Message       any // 预警消息
	ProcessRemark any // 处理备注
	ProcessorId   any // 处理人ID
	ProcessedAt   any // 处理时间
	TriggerAt     any // 触发时间
	CreatedAt     any // 创建时间
	UpdatedAt     any // 更新时间
	DeletedAt     any // 删除时间
}
