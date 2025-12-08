// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BargainRecordDao is the data access object for the table bargain_record.
type BargainRecordDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  BargainRecordColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// BargainRecordColumns defines and stores column names for the table bargain_record.
type BargainRecordColumns struct {
	Id            string // 砍价记录ID
	BargainId     string // 砍价活动ID
	UserId        string // 用户ID
	OriginalPrice string // 原价
	BargainPrice  string // 砍价后价格
	BargainAmount string // 砍价金额
	IpAddress     string // IP地址
	UserAgent     string // 用户代理
	CreatedAt     string // 创建时间
	DeletedAt     string // 删除时间
}

// bargainRecordColumns holds the columns for the table bargain_record.
var bargainRecordColumns = BargainRecordColumns{
	Id:            "id",
	BargainId:     "bargain_id",
	UserId:        "user_id",
	OriginalPrice: "original_price",
	BargainPrice:  "bargain_price",
	BargainAmount: "bargain_amount",
	IpAddress:     "ip_address",
	UserAgent:     "user_agent",
	CreatedAt:     "created_at",
	DeletedAt:     "deleted_at",
}

// NewBargainRecordDao creates and returns a new DAO object for table data access.
func NewBargainRecordDao(handlers ...gdb.ModelHandler) *BargainRecordDao {
	return &BargainRecordDao{
		group:    "default",
		table:    "bargain_record",
		columns:  bargainRecordColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *BargainRecordDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *BargainRecordDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *BargainRecordDao) Columns() BargainRecordColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *BargainRecordDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *BargainRecordDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *BargainRecordDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
