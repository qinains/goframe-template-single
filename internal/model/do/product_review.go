// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductReview is the golang structure of table product_review for DAO operations like Where/Data.
type ProductReview struct {
	g.Meta             `orm:"table:product_review, do:true"`
	Id                 any // 评价ID
	ProductId          any // 商品ID
	OrderId            any // 订单ID
	OrderItemId        any // 订单项ID
	UserId             any // 用户ID
	Rating             any // 评分:1-5星
	Title              any // 评价标题
	Content            any // 评价内容
	Images             any // 评价图片(JSON数组)
	Tags               any // 评价标签(逗号分隔)
	IsAnonymous        any // 是否匿名评价:0=否,1=是
	IsVerifiedPurchase any // 是否已验证购买:0=否,1=是
	HelpfulCount       any // 有用数
	NotHelpfulCount    any // 无用数
	Status             any // 状态:0=待审核,1=已发布,2=已拒绝,3=已隐藏
	AdminReply         any // 管理员回复
	AdminReplyAt       any // 管理员回复时间
	CreatedAt          any // 创建时间
	UpdatedAt          any // 更新时间
	DeletedAt          any // 删除时间
}
