// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PromotionProductDao is the data access object for the table promotion_product.
type PromotionProductDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  PromotionProductColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// PromotionProductColumns defines and stores column names for the table promotion_product.
type PromotionProductColumns struct {
	Id                string // 促销商品关联ID
	PromotionId       string // 促销活动ID
	ProductId         string // 商品ID
	SkuId             string // SKU ID (0表示适用于该商品所有SKU)
	DiscountType      string // 折扣类型(percentage,fixed_amount,price)
	DiscountValue     string // 折扣值
	MaxDiscountAmount string // 最大折扣金额
	StockLimit        string // 库存限制
	UserLimit         string // 用户购买限制
	IsActive          string // 是否启用
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
	DeletedAt         string // 删除时间
}

// promotionProductColumns holds the columns for the table promotion_product.
var promotionProductColumns = PromotionProductColumns{
	Id:                "id",
	PromotionId:       "promotion_id",
	ProductId:         "product_id",
	SkuId:             "sku_id",
	DiscountType:      "discount_type",
	DiscountValue:     "discount_value",
	MaxDiscountAmount: "max_discount_amount",
	StockLimit:        "stock_limit",
	UserLimit:         "user_limit",
	IsActive:          "is_active",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
	DeletedAt:         "deleted_at",
}

// NewPromotionProductDao creates and returns a new DAO object for table data access.
func NewPromotionProductDao(handlers ...gdb.ModelHandler) *PromotionProductDao {
	return &PromotionProductDao{
		group:    "default",
		table:    "promotion_product",
		columns:  promotionProductColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PromotionProductDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PromotionProductDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PromotionProductDao) Columns() PromotionProductColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PromotionProductDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PromotionProductDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PromotionProductDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
