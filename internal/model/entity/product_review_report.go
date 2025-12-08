// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ProductReviewReport is the golang structure for table product_review_report.
type ProductReviewReport struct {
	Id          uint64    `json:"id"          orm:"id"           description:"举报ID"`                   // 举报ID
	ReviewId    uint64    `json:"reviewId"    orm:"review_id"    description:"评价ID"`                   // 评价ID
	UserId      uint64    `json:"userId"      orm:"user_id"      description:"举报用户ID"`                 // 举报用户ID
	Reason      string    `json:"reason"      orm:"reason"       description:"举报原因"`                   // 举报原因
	Description string    `json:"description" orm:"description"  description:"举报描述"`                   // 举报描述
	Status      int       `json:"status"      orm:"status"       description:"处理状态:0=待处理,1=已处理,2=已忽略"` // 处理状态:0=待处理,1=已处理,2=已忽略
	AdminNote   string    `json:"adminNote"   orm:"admin_note"   description:"管理员备注"`                  // 管理员备注
	ProcessedBy uint64    `json:"processedBy" orm:"processed_by" description:"处理人ID"`                  // 处理人ID
	ProcessedAt time.Time `json:"processedAt" orm:"processed_at" description:"处理时间"`                   // 处理时间
	CreatedAt   time.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`                   // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`                   // 更新时间
	DeletedAt   time.Time `json:"deletedAt"   orm:"deleted_at"   description:"删除时间"`                   // 删除时间
}
