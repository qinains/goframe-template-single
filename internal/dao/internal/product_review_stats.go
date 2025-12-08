// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductReviewStatsDao is the data access object for the table product_review_stats.
type ProductReviewStatsDao struct {
	table    string                    // table is the underlying table name of the DAO.
	group    string                    // group is the database configuration group name of the current DAO.
	columns  ProductReviewStatsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler        // handlers for customized model modification.
}

// ProductReviewStatsColumns defines and stores column names for the table product_review_stats.
type ProductReviewStatsColumns struct {
	Id                    string // 统计ID
	ProductId             string // 商品ID
	TotalReviews          string // 总评价数
	AverageRating         string // 平均评分
	Rating1Count          string // 1星评价数
	Rating2Count          string // 2星评价数
	Rating3Count          string // 3星评价数
	Rating4Count          string // 4星评价数
	Rating5Count          string // 5星评价数
	VerifiedPurchaseCount string // 已验证购买评价数
	ImageReviewCount      string // 有图评价数
	LastReviewId          string // 最后一条评价ID
	LastReviewAt          string // 最后评价时间
	CreatedAt             string // 创建时间
	UpdatedAt             string // 更新时间
	DeletedAt             string // 删除时间
}

// productReviewStatsColumns holds the columns for the table product_review_stats.
var productReviewStatsColumns = ProductReviewStatsColumns{
	Id:                    "id",
	ProductId:             "product_id",
	TotalReviews:          "total_reviews",
	AverageRating:         "average_rating",
	Rating1Count:          "rating_1_count",
	Rating2Count:          "rating_2_count",
	Rating3Count:          "rating_3_count",
	Rating4Count:          "rating_4_count",
	Rating5Count:          "rating_5_count",
	VerifiedPurchaseCount: "verified_purchase_count",
	ImageReviewCount:      "image_review_count",
	LastReviewId:          "last_review_id",
	LastReviewAt:          "last_review_at",
	CreatedAt:             "created_at",
	UpdatedAt:             "updated_at",
	DeletedAt:             "deleted_at",
}

// NewProductReviewStatsDao creates and returns a new DAO object for table data access.
func NewProductReviewStatsDao(handlers ...gdb.ModelHandler) *ProductReviewStatsDao {
	return &ProductReviewStatsDao{
		group:    "default",
		table:    "product_review_stats",
		columns:  productReviewStatsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductReviewStatsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductReviewStatsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductReviewStatsDao) Columns() ProductReviewStatsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductReviewStatsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductReviewStatsDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *ProductReviewStatsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
