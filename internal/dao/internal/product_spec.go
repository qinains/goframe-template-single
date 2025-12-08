// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpecDao is the data access object for the table product_spec.
type ProductSpecDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductSpecColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductSpecColumns defines and stores column names for the table product_spec.
type ProductSpecColumns struct {
	Id        string // 规格ID
	ProductId string // 产品ID
	Name      string // 规格名称，如颜色、尺寸
	Type      string // 规格类型:option=选项,text=文本,number=数字,image=图片
	Required  string // 是否必选
	SortOrder string // 排序
	Status    string // 状态:80=启用,20=禁用
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	DeletedAt string // 删除时间
}

// productSpecColumns holds the columns for the table product_spec.
var productSpecColumns = ProductSpecColumns{
	Id:        "id",
	ProductId: "product_id",
	Name:      "name",
	Type:      "type",
	Required:  "required",
	SortOrder: "sort_order",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewProductSpecDao creates and returns a new DAO object for table data access.
func NewProductSpecDao(handlers ...gdb.ModelHandler) *ProductSpecDao {
	return &ProductSpecDao{
		group:    "default",
		table:    "product_spec",
		columns:  productSpecColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductSpecDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductSpecDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductSpecDao) Columns() ProductSpecColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductSpecDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductSpecDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ProductSpecDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
