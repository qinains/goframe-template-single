// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PaymentMethodDao is the data access object for the table payment_method.
type PaymentMethodDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  PaymentMethodColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// PaymentMethodColumns defines and stores column names for the table payment_method.
type PaymentMethodColumns struct {
	Id          string // 支付方式ID
	Code        string // 支付方式编码
	Name        string // 支付方式名称
	Provider    string // 支付提供商:wechat=微信,alipay=支付宝,stripe=Stripe
	Type        string // 支付类型:online=在线支付,offline=线下支付
	Description string // 支付方式描述
	Icon        string // 支付方式图标
	Config      string // 支付配置(JSON格式)
	Enabled     string // 是否启用
	SortOrder   string // 排序
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 删除时间
}

// paymentMethodColumns holds the columns for the table payment_method.
var paymentMethodColumns = PaymentMethodColumns{
	Id:          "id",
	Code:        "code",
	Name:        "name",
	Provider:    "provider",
	Type:        "type",
	Description: "description",
	Icon:        "icon",
	Config:      "config",
	Enabled:     "enabled",
	SortOrder:   "sort_order",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewPaymentMethodDao creates and returns a new DAO object for table data access.
func NewPaymentMethodDao(handlers ...gdb.ModelHandler) *PaymentMethodDao {
	return &PaymentMethodDao{
		group:    "default",
		table:    "payment_method",
		columns:  paymentMethodColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PaymentMethodDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PaymentMethodDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PaymentMethodDao) Columns() PaymentMethodColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PaymentMethodDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PaymentMethodDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PaymentMethodDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
