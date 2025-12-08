// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpecValueDao is the data access object for the table product_spec_value.
type ProductSpecValueDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  ProductSpecValueColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// ProductSpecValueColumns defines and stores column names for the table product_spec_value.
type ProductSpecValueColumns struct {
	Id              string // 规格值ID
	SpecId          string // 规格ID
	Value           string // 规格值
	DisplayValue    string // 显示值
	ImageUrl        string // 图片URL(当规格类型为image时)
	PriceAdjustment string // 价格调整
	StockAdjustment string // 库存调整
	SortOrder       string // 排序
	Status          string // 状态:80=启用,20=禁用
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
	DeletedAt       string // 删除时间
}

// productSpecValueColumns holds the columns for the table product_spec_value.
var productSpecValueColumns = ProductSpecValueColumns{
	Id:              "id",
	SpecId:          "spec_id",
	Value:           "value",
	DisplayValue:    "display_value",
	ImageUrl:        "image_url",
	PriceAdjustment: "price_adjustment",
	StockAdjustment: "stock_adjustment",
	SortOrder:       "sort_order",
	Status:          "status",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
}

// NewProductSpecValueDao creates and returns a new DAO object for table data access.
func NewProductSpecValueDao(handlers ...gdb.ModelHandler) *ProductSpecValueDao {
	return &ProductSpecValueDao{
		group:    "default",
		table:    "product_spec_value",
		columns:  productSpecValueColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductSpecValueDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductSpecValueDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductSpecValueDao) Columns() ProductSpecValueColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductSpecValueDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductSpecValueDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ProductSpecValueDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
