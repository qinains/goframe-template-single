// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SafetyStockDao is the data access object for the table safety_stock.
type SafetyStockDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SafetyStockColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SafetyStockColumns defines and stores column names for the table safety_stock.
type SafetyStockColumns struct {
	Id              string // 安全库存ID
	ProductId       string // 商品ID
	SkuId           string // SKU ID
	WarehouseId     string // 仓库ID
	Method          string // 计算方法(fixed,percentage,statistical,min_max,service_level,demand)
	MinLevel        string // 最低库存
	MaxLevel        string // 最高库存
	CurrentStock    string // 当前库存
	ReorderPoint    string // 再订货点
	ReorderQuantity string // 再订货量
	LeadAt          string // 前置时间
	ServiceLevel    string // 服务水平
	SafetyFactor    string // 安全系数
	DemandForecast  string // 需求预测
	IsActive        string // 是否启用
	Description     string // 描述
	LastOptimizedAt string // 最后优化时间
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
	DeletedAt       string // 删除时间
}

// safetyStockColumns holds the columns for the table safety_stock.
var safetyStockColumns = SafetyStockColumns{
	Id:              "id",
	ProductId:       "product_id",
	SkuId:           "sku_id",
	WarehouseId:     "warehouse_id",
	Method:          "method",
	MinLevel:        "min_level",
	MaxLevel:        "max_level",
	CurrentStock:    "current_stock",
	ReorderPoint:    "reorder_point",
	ReorderQuantity: "reorder_quantity",
	LeadAt:          "lead_at",
	ServiceLevel:    "service_level",
	SafetyFactor:    "safety_factor",
	DemandForecast:  "demand_forecast",
	IsActive:        "is_active",
	Description:     "description",
	LastOptimizedAt: "last_optimized_at",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
}

// NewSafetyStockDao creates and returns a new DAO object for table data access.
func NewSafetyStockDao(handlers ...gdb.ModelHandler) *SafetyStockDao {
	return &SafetyStockDao{
		group:    "default",
		table:    "safety_stock",
		columns:  safetyStockColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SafetyStockDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SafetyStockDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SafetyStockDao) Columns() SafetyStockColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SafetyStockDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SafetyStockDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SafetyStockDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
