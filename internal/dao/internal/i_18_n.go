// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// I18NDao is the data access object for the table i18n.
type I18NDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  I18NColumns        // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// I18NColumns defines and stores column names for the table i18n.
type I18NColumns struct {
	Id          string // 主键ID
	Language    string // 语言代码
	Module      string // 模块
	Key         string // 翻译键
	Value       string // 翻译值
	Description string // 描述
	Status      string // 状态:80=启用,99=禁用
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 删除时间
}

// i18NColumns holds the columns for the table i18n.
var i18NColumns = I18NColumns{
	Id:          "id",
	Language:    "language",
	Module:      "module",
	Key:         "key",
	Value:       "value",
	Description: "description",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewI18NDao creates and returns a new DAO object for table data access.
func NewI18NDao(handlers ...gdb.ModelHandler) *I18NDao {
	return &I18NDao{
		group:    "default",
		table:    "i18n",
		columns:  i18NColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *I18NDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *I18NDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *I18NDao) Columns() I18NColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *I18NDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *I18NDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *I18NDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
