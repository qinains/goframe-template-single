// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Promotion is the golang structure for table promotion.
type Promotion struct {
	Id          uint64    `json:"id"          orm:"id"          description:"促销活动ID"`                                                  // 促销活动ID
	Name        string    `json:"name"        orm:"name"        description:"促销活动名称"`                                                  // 促销活动名称
	Type        string    `json:"type"        orm:"type"        description:"促销类型(discount,flash_sale,bargain,group_buy,gift,coupon)"` // 促销类型(discount,flash_sale,bargain,group_buy,gift,coupon)
	Status      int       `json:"status"      orm:"status"      description:"状态:10=草稿,20=启用,30=暂停,40=过期,99=取消"`                        // 状态:10=草稿,20=启用,30=暂停,40=过期,99=取消
	Description string    `json:"description" orm:"description" description:"促销描述"`                                                    // 促销描述
	StartAt     time.Time `json:"startAt"     orm:"start_at"    description:"开始时间"`                                                    // 开始时间
	EndAt       time.Time `json:"endAt"       orm:"end_at"      description:"结束时间"`                                                    // 结束时间
	Priority    int       `json:"priority"    orm:"priority"    description:"优先级"`                                                     // 优先级
	IsActive    int       `json:"isActive"    orm:"is_active"   description:"是否启用"`                                                    // 是否启用
	Config      string    `json:"config"      orm:"config"      description:"促销配置(JSON)"`                                              // 促销配置(JSON)
	CreatedAt   time.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`                                                    // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`                                                    // 更新时间
	DeletedAt   time.Time `json:"deletedAt"   orm:"deleted_at"  description:"删除时间"`                                                    // 删除时间
}
