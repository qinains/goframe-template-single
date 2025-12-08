// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ReplenishmentDao is the data access object for the table replenishment.
type ReplenishmentDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  ReplenishmentColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// ReplenishmentColumns defines and stores column names for the table replenishment.
type ReplenishmentColumns struct {
	Id                string // 补货记录ID
	ProductId         string // 商品ID
	SkuId             string // SKU ID
	WarehouseId       string // 仓库ID
	ReplenishmentType string // 补货策略(manual,auto,scheduled,predictive,vendor)
	Quantity          string // 补货数量
	ReceivedQuantity  string // 实际收货数量
	SupplierId        string // 供应商ID
	EstimatedCost     string // 预估成本
	ActualCost        string // 实际成本
	Priority          string // 优先级(1-10)
	Status            string // 状态:10=待处理,20=已批准,30=已订购,40=已发货,50=已送达,99=已取消
	ExpectedDate      string // 预计到货日期
	ActualDate        string // 实际到货日期
	LeadAt            string // 前置时间(天)
	Reason            string // 补货原因
	InternalRemark    string // 内部备注
	ExternalRemark    string // 外部备注
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
	DeletedAt         string // 删除时间
}

// replenishmentColumns holds the columns for the table replenishment.
var replenishmentColumns = ReplenishmentColumns{
	Id:                "id",
	ProductId:         "product_id",
	SkuId:             "sku_id",
	WarehouseId:       "warehouse_id",
	ReplenishmentType: "replenishment_type",
	Quantity:          "quantity",
	ReceivedQuantity:  "received_quantity",
	SupplierId:        "supplier_id",
	EstimatedCost:     "estimated_cost",
	ActualCost:        "actual_cost",
	Priority:          "priority",
	Status:            "status",
	ExpectedDate:      "expected_date",
	ActualDate:        "actual_date",
	LeadAt:            "lead_at",
	Reason:            "reason",
	InternalRemark:    "internal_remark",
	ExternalRemark:    "external_remark",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
	DeletedAt:         "deleted_at",
}

// NewReplenishmentDao creates and returns a new DAO object for table data access.
func NewReplenishmentDao(handlers ...gdb.ModelHandler) *ReplenishmentDao {
	return &ReplenishmentDao{
		group:    "default",
		table:    "replenishment",
		columns:  replenishmentColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ReplenishmentDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ReplenishmentDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ReplenishmentDao) Columns() ReplenishmentColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ReplenishmentDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ReplenishmentDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ReplenishmentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
