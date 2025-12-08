// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ShippingTrackDao is the data access object for the table shipping_track.
type ShippingTrackDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  ShippingTrackColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// ShippingTrackColumns defines and stores column names for the table shipping_track.
type ShippingTrackColumns struct {
	Id                  string // 物流轨迹ID
	ShippingId          string // 物流记录ID
	TrackingAt          string // 轨迹时间
	TrackingStatus      string // 轨迹状态
	TrackingDescription string // 轨迹描述
	TrackingLocation    string // 轨迹位置
	OperatorName        string // 操作员
	OperatorContact     string // 联系方式
	CreatedAt           string // 创建时间
	DeletedAt           string // 删除时间
}

// shippingTrackColumns holds the columns for the table shipping_track.
var shippingTrackColumns = ShippingTrackColumns{
	Id:                  "id",
	ShippingId:          "shipping_id",
	TrackingAt:          "tracking_at",
	TrackingStatus:      "tracking_status",
	TrackingDescription: "tracking_description",
	TrackingLocation:    "tracking_location",
	OperatorName:        "operator_name",
	OperatorContact:     "operator_contact",
	CreatedAt:           "created_at",
	DeletedAt:           "deleted_at",
}

// NewShippingTrackDao creates and returns a new DAO object for table data access.
func NewShippingTrackDao(handlers ...gdb.ModelHandler) *ShippingTrackDao {
	return &ShippingTrackDao{
		group:    "default",
		table:    "shipping_track",
		columns:  shippingTrackColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ShippingTrackDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ShippingTrackDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ShippingTrackDao) Columns() ShippingTrackColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ShippingTrackDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ShippingTrackDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ShippingTrackDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
