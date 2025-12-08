// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductReviewDao is the data access object for the table product_review.
type ProductReviewDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  ProductReviewColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// ProductReviewColumns defines and stores column names for the table product_review.
type ProductReviewColumns struct {
	Id                 string // 评价ID
	ProductId          string // 商品ID
	OrderId            string // 订单ID
	OrderItemId        string // 订单项ID
	UserId             string // 用户ID
	Rating             string // 评分:1-5星
	Title              string // 评价标题
	Content            string // 评价内容
	Images             string // 评价图片(JSON数组)
	Tags               string // 评价标签(逗号分隔)
	IsAnonymous        string // 是否匿名评价:0=否,1=是
	IsVerifiedPurchase string // 是否已验证购买:0=否,1=是
	HelpfulCount       string // 有用数
	NotHelpfulCount    string // 无用数
	Status             string // 状态:0=待审核,1=已发布,2=已拒绝,3=已隐藏
	AdminReply         string // 管理员回复
	AdminReplyAt       string // 管理员回复时间
	CreatedAt          string // 创建时间
	UpdatedAt          string // 更新时间
	DeletedAt          string // 删除时间
}

// productReviewColumns holds the columns for the table product_review.
var productReviewColumns = ProductReviewColumns{
	Id:                 "id",
	ProductId:          "product_id",
	OrderId:            "order_id",
	OrderItemId:        "order_item_id",
	UserId:             "user_id",
	Rating:             "rating",
	Title:              "title",
	Content:            "content",
	Images:             "images",
	Tags:               "tags",
	IsAnonymous:        "is_anonymous",
	IsVerifiedPurchase: "is_verified_purchase",
	HelpfulCount:       "helpful_count",
	NotHelpfulCount:    "not_helpful_count",
	Status:             "status",
	AdminReply:         "admin_reply",
	AdminReplyAt:       "admin_reply_at",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
	DeletedAt:          "deleted_at",
}

// NewProductReviewDao creates and returns a new DAO object for table data access.
func NewProductReviewDao(handlers ...gdb.ModelHandler) *ProductReviewDao {
	return &ProductReviewDao{
		group:    "default",
		table:    "product_review",
		columns:  productReviewColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductReviewDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductReviewDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductReviewDao) Columns() ProductReviewColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductReviewDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductReviewDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ProductReviewDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
