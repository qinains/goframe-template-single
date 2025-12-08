// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserCouponDao is the data access object for the table user_coupon.
type UserCouponDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserCouponColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserCouponColumns defines and stores column names for the table user_coupon.
type UserCouponColumns struct {
	Id        string // 用户优惠券ID
	UserId    string // 用户ID
	CouponId  string // 优惠券ID
	OrderId   string // 使用的订单ID
	Status    string // 状态:10=可用,20=已使用,30=已过期
	UsedAt    string // 使用时间
	ExpiresAt string // 过期时间
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	DeletedAt string // 删除时间
}

// userCouponColumns holds the columns for the table user_coupon.
var userCouponColumns = UserCouponColumns{
	Id:        "id",
	UserId:    "user_id",
	CouponId:  "coupon_id",
	OrderId:   "order_id",
	Status:    "status",
	UsedAt:    "used_at",
	ExpiresAt: "expires_at",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewUserCouponDao creates and returns a new DAO object for table data access.
func NewUserCouponDao(handlers ...gdb.ModelHandler) *UserCouponDao {
	return &UserCouponDao{
		group:    "default",
		table:    "user_coupon",
		columns:  userCouponColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserCouponDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserCouponDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserCouponDao) Columns() UserCouponColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserCouponDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserCouponDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserCouponDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
