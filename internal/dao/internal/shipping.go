// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ShippingDao is the data access object for the table shipping.
type ShippingDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ShippingColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ShippingColumns defines and stores column names for the table shipping.
type ShippingColumns struct {
	Id                string // 物流记录ID
	ShippingNo        string // 物流单号
	OrderId           string // 订单ID
	ShippingCompanyId string // 物流公司ID
	SenderInfo        string // 发件人信息(JSON格式)
	ReceiverInfo      string // 收件人信息(JSON格式)
	PackageInfo       string // 包裹信息(JSON格式)
	Weight            string // 重量(kg)
	Dimensions        string // 尺寸(JSON格式)
	ShippingFee       string // 运费
	Currency          string // 货币单位
	Status            string // 物流状态:10=待发货,20=已发货,30=运输中,40=派送中,50=已送达,60=配送失败,70=已退回
	ShippedAt         string // 发货时间
	DeliveredAt       string // 送达时间
	ReturnedAt        string // 退回时间
	Remark            string // 备注
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
	DeletedAt         string // 删除时间
}

// shippingColumns holds the columns for the table shipping.
var shippingColumns = ShippingColumns{
	Id:                "id",
	ShippingNo:        "shipping_no",
	OrderId:           "order_id",
	ShippingCompanyId: "shipping_company_id",
	SenderInfo:        "sender_info",
	ReceiverInfo:      "receiver_info",
	PackageInfo:       "package_info",
	Weight:            "weight",
	Dimensions:        "dimensions",
	ShippingFee:       "shipping_fee",
	Currency:          "currency",
	Status:            "status",
	ShippedAt:         "shipped_at",
	DeliveredAt:       "delivered_at",
	ReturnedAt:        "returned_at",
	Remark:            "remark",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
	DeletedAt:         "deleted_at",
}

// NewShippingDao creates and returns a new DAO object for table data access.
func NewShippingDao(handlers ...gdb.ModelHandler) *ShippingDao {
	return &ShippingDao{
		group:    "default",
		table:    "shipping",
		columns:  shippingColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ShippingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ShippingDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ShippingDao) Columns() ShippingColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ShippingDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ShippingDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ShippingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
