// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductReviewHelpfulDao is the data access object for the table product_review_helpful.
type ProductReviewHelpfulDao struct {
	table    string                      // table is the underlying table name of the DAO.
	group    string                      // group is the database configuration group name of the current DAO.
	columns  ProductReviewHelpfulColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler          // handlers for customized model modification.
}

// ProductReviewHelpfulColumns defines and stores column names for the table product_review_helpful.
type ProductReviewHelpfulColumns struct {
	Id        string // 记录ID
	ReviewId  string // 评价ID
	UserId    string // 用户ID
	IsHelpful string // 是否有用:0=否,1=是
	IpAddress string // IP地址
	UserAgent string // 用户代理
	CreatedAt string // 创建时间
	DeletedAt string // 删除时间
}

// productReviewHelpfulColumns holds the columns for the table product_review_helpful.
var productReviewHelpfulColumns = ProductReviewHelpfulColumns{
	Id:        "id",
	ReviewId:  "review_id",
	UserId:    "user_id",
	IsHelpful: "is_helpful",
	IpAddress: "ip_address",
	UserAgent: "user_agent",
	CreatedAt: "created_at",
	DeletedAt: "deleted_at",
}

// NewProductReviewHelpfulDao creates and returns a new DAO object for table data access.
func NewProductReviewHelpfulDao(handlers ...gdb.ModelHandler) *ProductReviewHelpfulDao {
	return &ProductReviewHelpfulDao{
		group:    "default",
		table:    "product_review_helpful",
		columns:  productReviewHelpfulColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductReviewHelpfulDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductReviewHelpfulDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductReviewHelpfulDao) Columns() ProductReviewHelpfulColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductReviewHelpfulDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductReviewHelpfulDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ProductReviewHelpfulDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
