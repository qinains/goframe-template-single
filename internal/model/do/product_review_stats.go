// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductReviewStats is the golang structure of table product_review_stats for DAO operations like Where/Data.
type ProductReviewStats struct {
	g.Meta                `orm:"table:product_review_stats, do:true"`
	Id                    any // 统计ID
	ProductId             any // 商品ID
	TotalReviews          any // 总评价数
	AverageRating         any // 平均评分
	Rating1Count          any // 1星评价数
	Rating2Count          any // 2星评价数
	Rating3Count          any // 3星评价数
	Rating4Count          any // 4星评价数
	Rating5Count          any // 5星评价数
	VerifiedPurchaseCount any // 已验证购买评价数
	ImageReviewCount      any // 有图评价数
	LastReviewId          any // 最后一条评价ID
	LastReviewAt          any // 最后评价时间
	CreatedAt             any // 创建时间
	UpdatedAt             any // 更新时间
	DeletedAt             any // 删除时间
}
