// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductReviewReportDao is the data access object for the table product_review_report.
type ProductReviewReportDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  ProductReviewReportColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// ProductReviewReportColumns defines and stores column names for the table product_review_report.
type ProductReviewReportColumns struct {
	Id          string // 举报ID
	ReviewId    string // 评价ID
	UserId      string // 举报用户ID
	Reason      string // 举报原因
	Description string // 举报描述
	Status      string // 处理状态:0=待处理,1=已处理,2=已忽略
	AdminNote   string // 管理员备注
	ProcessedBy string // 处理人ID
	ProcessedAt string // 处理时间
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 删除时间
}

// productReviewReportColumns holds the columns for the table product_review_report.
var productReviewReportColumns = ProductReviewReportColumns{
	Id:          "id",
	ReviewId:    "review_id",
	UserId:      "user_id",
	Reason:      "reason",
	Description: "description",
	Status:      "status",
	AdminNote:   "admin_note",
	ProcessedBy: "processed_by",
	ProcessedAt: "processed_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewProductReviewReportDao creates and returns a new DAO object for table data access.
func NewProductReviewReportDao(handlers ...gdb.ModelHandler) *ProductReviewReportDao {
	return &ProductReviewReportDao{
		group:    "default",
		table:    "product_review_report",
		columns:  productReviewReportColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductReviewReportDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductReviewReportDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductReviewReportDao) Columns() ProductReviewReportColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductReviewReportDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductReviewReportDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ProductReviewReportDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
