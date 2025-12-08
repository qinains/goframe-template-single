// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// BargainRecord is the golang structure for table bargain_record.
type BargainRecord struct {
	Id            uint64    `json:"id"            orm:"id"             description:"砍价记录ID"` // 砍价记录ID
	BargainId     uint64    `json:"bargainId"     orm:"bargain_id"     description:"砍价活动ID"` // 砍价活动ID
	UserId        uint64    `json:"userId"        orm:"user_id"        description:"用户ID"`   // 用户ID
	OriginalPrice float64   `json:"originalPrice" orm:"original_price" description:"原价"`     // 原价
	BargainPrice  float64   `json:"bargainPrice"  orm:"bargain_price"  description:"砍价后价格"`  // 砍价后价格
	BargainAmount float64   `json:"bargainAmount" orm:"bargain_amount" description:"砍价金额"`   // 砍价金额
	IpAddress     string    `json:"ipAddress"     orm:"ip_address"     description:"IP地址"`   // IP地址
	UserAgent     string    `json:"userAgent"     orm:"user_agent"     description:"用户代理"`   // 用户代理
	CreatedAt     time.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`   // 创建时间
	DeletedAt     time.Time `json:"deletedAt"     orm:"deleted_at"     description:"删除时间"`   // 删除时间
}
