// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// InventoryAlert is the golang structure for table inventory_alert.
type InventoryAlert struct {
	Id                 uint64    `json:"id"                 orm:"id"                  description:"预警ID"`                                                          // 预警ID
	Name               string    `json:"name"               orm:"name"                description:"预警名称"`                                                          // 预警名称
	Type               string    `json:"type"               orm:"type"                description:"预警类型(low_stock,over_stock,expiry_stock,abnormal,safety_stock)"` // 预警类型(low_stock,over_stock,expiry_stock,abnormal,safety_stock)
	Level              string    `json:"level"              orm:"level"               description:"预警级别(info,warning,error,critical)"`                             // 预警级别(info,warning,error,critical)
	ProductId          uint64    `json:"productId"          orm:"product_id"          description:"商品ID"`                                                          // 商品ID
	SkuId              uint64    `json:"skuId"              orm:"sku_id"              description:"SKU ID"`                                                        // SKU ID
	WarehouseId        uint64    `json:"warehouseId"        orm:"warehouse_id"        description:"仓库ID"`                                                          // 仓库ID
	TriggerCondition   string    `json:"triggerCondition"   orm:"trigger_condition"   description:"触发条件(less_than,less_equal,greater_than,greater_equal,equal)"`   // 触发条件(less_than,less_equal,greater_than,greater_equal,equal)
	ThresholdValue     float64   `json:"thresholdValue"     orm:"threshold_value"     description:"阈值"`                                                            // 阈值
	NotificationMethod string    `json:"notificationMethod" orm:"notification_method" description:"通知方式(JSON数组)"`                                                  // 通知方式(JSON数组)
	IsActive           int       `json:"isActive"           orm:"is_active"           description:"是否启用"`                                                          // 是否启用
	Status             int       `json:"status"             orm:"status"              description:"状态:80=启用,20=禁用,30=待处理,40=已解决,50=已忽略"`                           // 状态:80=启用,20=禁用,30=待处理,40=已解决,50=已忽略
	LastTriggeredAt    time.Time `json:"lastTriggeredAt"    orm:"last_triggered_at"   description:"最后触发时间"`                                                        // 最后触发时间
	TriggerCount       int       `json:"triggerCount"       orm:"trigger_count"       description:"触发次数"`                                                          // 触发次数
	Description        string    `json:"description"        orm:"description"         description:"预警描述"`                                                          // 预警描述
	CreatedBy          uint64    `json:"createdBy"          orm:"created_by"          description:"创建人ID"`                                                         // 创建人ID
	UpdatedBy          uint64    `json:"updatedBy"          orm:"updated_by"          description:"更新人ID"`                                                         // 更新人ID
	IsDeleted          int       `json:"isDeleted"          orm:"is_deleted"          description:"是否删除"`                                                          // 是否删除
	DeletedBy          uint64    `json:"deletedBy"          orm:"deleted_by"          description:"删除人ID"`                                                         // 删除人ID
	DeletedAt          time.Time `json:"deletedAt"          orm:"deleted_at"          description:"删除时间"`                                                          // 删除时间
	CreatedAt          time.Time `json:"createdAt"          orm:"created_at"          description:"创建时间"`                                                          // 创建时间
	UpdatedAt          time.Time `json:"updatedAt"          orm:"updated_at"          description:"更新时间"`                                                          // 更新时间
}
