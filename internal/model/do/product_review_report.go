// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductReviewReport is the golang structure of table product_review_report for DAO operations like Where/Data.
type ProductReviewReport struct {
	g.Meta      `orm:"table:product_review_report, do:true"`
	Id          any // 举报ID
	ReviewId    any // 评价ID
	UserId      any // 举报用户ID
	Reason      any // 举报原因
	Description any // 举报描述
	Status      any // 处理状态:0=待处理,1=已处理,2=已忽略
	AdminNote   any // 管理员备注
	ProcessedBy any // 处理人ID
	ProcessedAt any // 处理时间
	CreatedAt   any // 创建时间
	UpdatedAt   any // 更新时间
	DeletedAt   any // 删除时间
}
