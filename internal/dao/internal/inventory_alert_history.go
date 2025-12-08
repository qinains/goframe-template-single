// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// InventoryAlertHistoryDao is the data access object for the table inventory_alert_history.
type InventoryAlertHistoryDao struct {
	table    string                       // table is the underlying table name of the DAO.
	group    string                       // group is the database configuration group name of the current DAO.
	columns  InventoryAlertHistoryColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler           // handlers for customized model modification.
}

// InventoryAlertHistoryColumns defines and stores column names for the table inventory_alert_history.
type InventoryAlertHistoryColumns struct {
	Id            string // 历史ID
	AlertId       string // 预警ID
	AlertName     string // 预警名称
	Type          string // 预警类型
	Level         string // 预警级别
	Status        string // 状态:10=待处理,20=处理中,30=已解决,50=已忽略
	TriggerType   string // 触发类型
	TriggerData   string // 触发数据
	ProductData   string // 产品数据
	Message       string // 预警消息
	ProcessRemark string // 处理备注
	ProcessorId   string // 处理人ID
	ProcessedAt   string // 处理时间
	TriggerAt     string // 触发时间
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	DeletedAt     string // 删除时间
}

// inventoryAlertHistoryColumns holds the columns for the table inventory_alert_history.
var inventoryAlertHistoryColumns = InventoryAlertHistoryColumns{
	Id:            "id",
	AlertId:       "alert_id",
	AlertName:     "alert_name",
	Type:          "type",
	Level:         "level",
	Status:        "status",
	TriggerType:   "trigger_type",
	TriggerData:   "trigger_data",
	ProductData:   "product_data",
	Message:       "message",
	ProcessRemark: "process_remark",
	ProcessorId:   "processor_id",
	ProcessedAt:   "processed_at",
	TriggerAt:     "trigger_at",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	DeletedAt:     "deleted_at",
}

// NewInventoryAlertHistoryDao creates and returns a new DAO object for table data access.
func NewInventoryAlertHistoryDao(handlers ...gdb.ModelHandler) *InventoryAlertHistoryDao {
	return &InventoryAlertHistoryDao{
		group:    "default",
		table:    "inventory_alert_history",
		columns:  inventoryAlertHistoryColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *InventoryAlertHistoryDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *InventoryAlertHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *InventoryAlertHistoryDao) Columns() InventoryAlertHistoryColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *InventoryAlertHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *InventoryAlertHistoryDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *InventoryAlertHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
