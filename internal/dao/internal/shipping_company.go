// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ShippingCompanyDao is the data access object for the table shipping_company.
type ShippingCompanyDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  ShippingCompanyColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// ShippingCompanyColumns defines and stores column names for the table shipping_company.
type ShippingCompanyColumns struct {
	Id                  string // 物流公司ID
	Code                string // 物流公司编码
	Name                string // 物流公司名称
	Website             string // 官方网站
	Phone               string // 客服电话
	Description         string // 描述
	TrackingUrlTemplate string // 物流查询URL模板
	Enabled             string // 是否启用
	SortOrder           string // 排序
	CreatedAt           string // 创建时间
	UpdatedAt           string // 更新时间
}

// shippingCompanyColumns holds the columns for the table shipping_company.
var shippingCompanyColumns = ShippingCompanyColumns{
	Id:                  "id",
	Code:                "code",
	Name:                "name",
	Website:             "website",
	Phone:               "phone",
	Description:         "description",
	TrackingUrlTemplate: "tracking_url_template",
	Enabled:             "enabled",
	SortOrder:           "sort_order",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
}

// NewShippingCompanyDao creates and returns a new DAO object for table data access.
func NewShippingCompanyDao(handlers ...gdb.ModelHandler) *ShippingCompanyDao {
	return &ShippingCompanyDao{
		group:    "default",
		table:    "shipping_company",
		columns:  shippingCompanyColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ShippingCompanyDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ShippingCompanyDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ShippingCompanyDao) Columns() ShippingCompanyColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ShippingCompanyDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ShippingCompanyDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ShippingCompanyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
