// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StockMovementDao is the data access object for the table stock_movement.
type StockMovementDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  StockMovementColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// StockMovementColumns defines and stores column names for the table stock_movement.
type StockMovementColumns struct {
	Id            string // 记录ID
	ProductId     string // 商品ID
	SkuId         string // SKU ID
	WarehouseId   string // 仓库ID
	ChangeType    string // 变动类型(in,out,adjust,transfer,damage,expired,return)
	Quantity      string // 变动数量(正数为入库，负数为出库)
	BeforeStock   string // 变动前库存
	AfterStock    string // 变动后库存
	Reason        string // 变动原因
	ReferenceId   string // 关联ID(订单ID、补货ID等)
	ReferenceType string // 关联类型(order,replenishment,adjust等)
	OperatorId    string // 操作人ID
	Remark        string // 备注
	OperateAt     string // 操作时间
	CreatedAt     string // 创建时间
	DeletedAt     string // 删除时间
}

// stockMovementColumns holds the columns for the table stock_movement.
var stockMovementColumns = StockMovementColumns{
	Id:            "id",
	ProductId:     "product_id",
	SkuId:         "sku_id",
	WarehouseId:   "warehouse_id",
	ChangeType:    "change_type",
	Quantity:      "quantity",
	BeforeStock:   "before_stock",
	AfterStock:    "after_stock",
	Reason:        "reason",
	ReferenceId:   "reference_id",
	ReferenceType: "reference_type",
	OperatorId:    "operator_id",
	Remark:        "remark",
	OperateAt:     "operate_at",
	CreatedAt:     "created_at",
	DeletedAt:     "deleted_at",
}

// NewStockMovementDao creates and returns a new DAO object for table data access.
func NewStockMovementDao(handlers ...gdb.ModelHandler) *StockMovementDao {
	return &StockMovementDao{
		group:    "default",
		table:    "stock_movement",
		columns:  stockMovementColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *StockMovementDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *StockMovementDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *StockMovementDao) Columns() StockMovementColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *StockMovementDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *StockMovementDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *StockMovementDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
