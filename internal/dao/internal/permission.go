// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PermissionDao is the data access object for the table permission.
type PermissionDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  PermissionColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// PermissionColumns defines and stores column names for the table permission.
type PermissionColumns struct {
	Id        string // 权限ID
	Name      string // 权限名称
	Code      string // 权限编码
	Type      string // 权限类型: menu=菜单, button=按钮, api=接口
	Path      string // 路径
	Method    string // HTTP方法
	ParentId  string // 父级ID
	SortOrder string // 排序
	Status    string // 状态:80=启用,99=禁用
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	DeletedAt string // 删除时间
}

// permissionColumns holds the columns for the table permission.
var permissionColumns = PermissionColumns{
	Id:        "id",
	Name:      "name",
	Code:      "code",
	Type:      "type",
	Path:      "path",
	Method:    "method",
	ParentId:  "parent_id",
	SortOrder: "sort_order",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewPermissionDao creates and returns a new DAO object for table data access.
func NewPermissionDao(handlers ...gdb.ModelHandler) *PermissionDao {
	return &PermissionDao{
		group:    "default",
		table:    "permission",
		columns:  permissionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PermissionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PermissionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PermissionDao) Columns() PermissionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PermissionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PermissionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PermissionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
