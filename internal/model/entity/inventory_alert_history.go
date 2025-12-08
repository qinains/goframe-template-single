// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// InventoryAlertHistory is the golang structure for table inventory_alert_history.
type InventoryAlertHistory struct {
	Id            uint64    `json:"id"            orm:"id"             description:"历史ID"`                           // 历史ID
	AlertId       uint64    `json:"alertId"       orm:"alert_id"       description:"预警ID"`                           // 预警ID
	AlertName     string    `json:"alertName"     orm:"alert_name"     description:"预警名称"`                           // 预警名称
	Type          string    `json:"type"          orm:"type"           description:"预警类型"`                           // 预警类型
	Level         string    `json:"level"         orm:"level"          description:"预警级别"`                           // 预警级别
	Status        int       `json:"status"        orm:"status"         description:"状态:10=待处理,20=处理中,30=已解决,50=已忽略"` // 状态:10=待处理,20=处理中,30=已解决,50=已忽略
	TriggerType   string    `json:"triggerType"   orm:"trigger_type"   description:"触发类型"`                           // 触发类型
	TriggerData   string    `json:"triggerData"   orm:"trigger_data"   description:"触发数据"`                           // 触发数据
	ProductData   string    `json:"productData"   orm:"product_data"   description:"产品数据"`                           // 产品数据
	Message       string    `json:"message"       orm:"message"        description:"预警消息"`                           // 预警消息
	ProcessRemark string    `json:"processRemark" orm:"process_remark" description:"处理备注"`                           // 处理备注
	ProcessorId   uint64    `json:"processorId"   orm:"processor_id"   description:"处理人ID"`                          // 处理人ID
	ProcessedAt   time.Time `json:"processedAt"   orm:"processed_at"   description:"处理时间"`                           // 处理时间
	TriggerAt     time.Time `json:"triggerAt"     orm:"trigger_at"     description:"触发时间"`                           // 触发时间
	CreatedAt     time.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`                           // 创建时间
	UpdatedAt     time.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`                           // 更新时间
	DeletedAt     time.Time `json:"deletedAt"     orm:"deleted_at"     description:"删除时间"`                           // 删除时间
}
