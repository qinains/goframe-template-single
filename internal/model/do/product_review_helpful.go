// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductReviewHelpful is the golang structure of table product_review_helpful for DAO operations like Where/Data.
type ProductReviewHelpful struct {
	g.Meta    `orm:"table:product_review_helpful, do:true"`
	Id        any // 记录ID
	ReviewId  any // 评价ID
	UserId    any // 用户ID
	IsHelpful any // 是否有用:0=否,1=是
	IpAddress any // IP地址
	UserAgent any // 用户代理
	CreatedAt any // 创建时间
	DeletedAt any // 删除时间
}
