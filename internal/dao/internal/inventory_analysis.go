// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// InventoryAnalysisDao is the data access object for the table inventory_analysis.
type InventoryAnalysisDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  InventoryAnalysisColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// InventoryAnalysisColumns defines and stores column names for the table inventory_analysis.
type InventoryAnalysisColumns struct {
	Id          string // 分析ID
	Name        string // 分析名称
	Type        string // 分析周期(daily,weekly,monthly,quarterly,yearly)
	Status      string // 状态:10=待处理,20=运行中,80=已完成,99=失败
	StartAt     string // 开始时间
	EndAt       string // 结束时间
	ProductId   string // 商品ID
	CategoryId  string // 分类ID
	WarehouseId string // 仓库ID
	SupplierId  string // 供应商ID
	Metrics     string // 分析指标
	Parameters  string // 分析参数
	ResultData  string // 分析结果
	Progress    string // 分析进度
	Description string // 分析描述
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 删除时间
}

// inventoryAnalysisColumns holds the columns for the table inventory_analysis.
var inventoryAnalysisColumns = InventoryAnalysisColumns{
	Id:          "id",
	Name:        "name",
	Type:        "type",
	Status:      "status",
	StartAt:     "start_at",
	EndAt:       "end_at",
	ProductId:   "product_id",
	CategoryId:  "category_id",
	WarehouseId: "warehouse_id",
	SupplierId:  "supplier_id",
	Metrics:     "metrics",
	Parameters:  "parameters",
	ResultData:  "result_data",
	Progress:    "progress",
	Description: "description",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewInventoryAnalysisDao creates and returns a new DAO object for table data access.
func NewInventoryAnalysisDao(handlers ...gdb.ModelHandler) *InventoryAnalysisDao {
	return &InventoryAnalysisDao{
		group:    "default",
		table:    "inventory_analysis",
		columns:  inventoryAnalysisColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *InventoryAnalysisDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *InventoryAnalysisDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *InventoryAnalysisDao) Columns() InventoryAnalysisColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *InventoryAnalysisDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *InventoryAnalysisDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *InventoryAnalysisDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
