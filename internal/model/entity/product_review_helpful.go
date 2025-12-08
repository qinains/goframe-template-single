// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ProductReviewHelpful is the golang structure for table product_review_helpful.
type ProductReviewHelpful struct {
	Id        uint64    `json:"id"        orm:"id"         description:"记录ID"`         // 记录ID
	ReviewId  uint64    `json:"reviewId"  orm:"review_id"  description:"评价ID"`         // 评价ID
	UserId    uint64    `json:"userId"    orm:"user_id"    description:"用户ID"`         // 用户ID
	IsHelpful int       `json:"isHelpful" orm:"is_helpful" description:"是否有用:0=否,1=是"` // 是否有用:0=否,1=是
	IpAddress string    `json:"ipAddress" orm:"ip_address" description:"IP地址"`         // IP地址
	UserAgent string    `json:"userAgent" orm:"user_agent" description:"用户代理"`         // 用户代理
	CreatedAt time.Time `json:"createdAt" orm:"created_at" description:"创建时间"`         // 创建时间
	DeletedAt time.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`         // 删除时间
}
