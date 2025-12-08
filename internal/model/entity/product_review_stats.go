// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// ProductReviewStats is the golang structure for table product_review_stats.
type ProductReviewStats struct {
	Id                    uint64    `json:"id"                    orm:"id"                      description:"统计ID"`     // 统计ID
	ProductId             uint64    `json:"productId"             orm:"product_id"              description:"商品ID"`     // 商品ID
	TotalReviews          uint      `json:"totalReviews"          orm:"total_reviews"           description:"总评价数"`     // 总评价数
	AverageRating         float64   `json:"averageRating"         orm:"average_rating"          description:"平均评分"`     // 平均评分
	Rating1Count          uint      `json:"rating1Count"          orm:"rating_1_count"          description:"1星评价数"`    // 1星评价数
	Rating2Count          uint      `json:"rating2Count"          orm:"rating_2_count"          description:"2星评价数"`    // 2星评价数
	Rating3Count          uint      `json:"rating3Count"          orm:"rating_3_count"          description:"3星评价数"`    // 3星评价数
	Rating4Count          uint      `json:"rating4Count"          orm:"rating_4_count"          description:"4星评价数"`    // 4星评价数
	Rating5Count          uint      `json:"rating5Count"          orm:"rating_5_count"          description:"5星评价数"`    // 5星评价数
	VerifiedPurchaseCount uint      `json:"verifiedPurchaseCount" orm:"verified_purchase_count" description:"已验证购买评价数"` // 已验证购买评价数
	ImageReviewCount      uint      `json:"imageReviewCount"      orm:"image_review_count"      description:"有图评价数"`    // 有图评价数
	LastReviewId          uint64    `json:"lastReviewId"          orm:"last_review_id"          description:"最后一条评价ID"` // 最后一条评价ID
	LastReviewAt          time.Time `json:"lastReviewAt"          orm:"last_review_at"          description:"最后评价时间"`   // 最后评价时间
	CreatedAt             time.Time `json:"createdAt"             orm:"created_at"              description:"创建时间"`     // 创建时间
	UpdatedAt             time.Time `json:"updatedAt"             orm:"updated_at"              description:"更新时间"`     // 更新时间
	DeletedAt             time.Time `json:"deletedAt"             orm:"deleted_at"              description:"删除时间"`     // 删除时间
}
