// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// Oauth2ClientDao is the data access object for the table oauth2_client.
type Oauth2ClientDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  Oauth2ClientColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// Oauth2ClientColumns defines and stores column names for the table oauth2_client.
type Oauth2ClientColumns struct {
	Id           string // 主键ID
	PartnerId    string // 合作商ID
	ClientId     string // 客户端ID
	ClientSecret string // 客户端密钥
	Name         string // 客户端名称
	Description  string // 客户端描述
	Status       string // 状态 80=启用 20=暂停 99=禁用
	ExpiresIn    string // 令牌过期时间（秒）
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
	DeletedAt    string // 删除时间
}

// oauth2ClientColumns holds the columns for the table oauth2_client.
var oauth2ClientColumns = Oauth2ClientColumns{
	Id:           "id",
	PartnerId:    "partner_id",
	ClientId:     "client_id",
	ClientSecret: "client_secret",
	Name:         "name",
	Description:  "description",
	Status:       "status",
	ExpiresIn:    "expires_in",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	DeletedAt:    "deleted_at",
}

// NewOauth2ClientDao creates and returns a new DAO object for table data access.
func NewOauth2ClientDao(handlers ...gdb.ModelHandler) *Oauth2ClientDao {
	return &Oauth2ClientDao{
		group:    "default",
		table:    "oauth2_client",
		columns:  oauth2ClientColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *Oauth2ClientDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *Oauth2ClientDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *Oauth2ClientDao) Columns() Oauth2ClientColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *Oauth2ClientDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *Oauth2ClientDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *Oauth2ClientDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
