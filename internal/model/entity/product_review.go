// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ProductReview is the golang structure for table product_review.
type ProductReview struct {
	Id                 uint64    `json:"id"                 orm:"id"                   description:"评价ID"`                       // 评价ID
	ProductId          uint64    `json:"productId"          orm:"product_id"           description:"商品ID"`                       // 商品ID
	OrderId            uint64    `json:"orderId"            orm:"order_id"             description:"订单ID"`                       // 订单ID
	OrderItemId        uint64    `json:"orderItemId"        orm:"order_item_id"        description:"订单项ID"`                      // 订单项ID
	UserId             uint64    `json:"userId"             orm:"user_id"              description:"用户ID"`                       // 用户ID
	Rating             int       `json:"rating"             orm:"rating"               description:"评分:1-5星"`                    // 评分:1-5星
	Title              string    `json:"title"              orm:"title"                description:"评价标题"`                       // 评价标题
	Content            string    `json:"content"            orm:"content"              description:"评价内容"`                       // 评价内容
	Images             string    `json:"images"             orm:"images"               description:"评价图片(JSON数组)"`               // 评价图片(JSON数组)
	Tags               string    `json:"tags"               orm:"tags"                 description:"评价标签(逗号分隔)"`                 // 评价标签(逗号分隔)
	IsAnonymous        int       `json:"isAnonymous"        orm:"is_anonymous"         description:"是否匿名评价:0=否,1=是"`             // 是否匿名评价:0=否,1=是
	IsVerifiedPurchase int       `json:"isVerifiedPurchase" orm:"is_verified_purchase" description:"是否已验证购买:0=否,1=是"`            // 是否已验证购买:0=否,1=是
	HelpfulCount       uint      `json:"helpfulCount"       orm:"helpful_count"        description:"有用数"`                        // 有用数
	NotHelpfulCount    uint      `json:"notHelpfulCount"    orm:"not_helpful_count"    description:"无用数"`                        // 无用数
	Status             int       `json:"status"             orm:"status"               description:"状态:0=待审核,1=已发布,2=已拒绝,3=已隐藏"` // 状态:0=待审核,1=已发布,2=已拒绝,3=已隐藏
	AdminReply         string    `json:"adminReply"         orm:"admin_reply"          description:"管理员回复"`                      // 管理员回复
	AdminReplyAt       time.Time `json:"adminReplyAt"       orm:"admin_reply_at"       description:"管理员回复时间"`                    // 管理员回复时间
	CreatedAt          time.Time `json:"createdAt"          orm:"created_at"           description:"创建时间"`                       // 创建时间
	UpdatedAt          time.Time `json:"updatedAt"          orm:"updated_at"           description:"更新时间"`                       // 更新时间
	DeletedAt          time.Time `json:"deletedAt"          orm:"deleted_at"           description:"删除时间"`                       // 删除时间
}
