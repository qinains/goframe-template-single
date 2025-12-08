// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// InventoryAlertDao is the data access object for the table inventory_alert.
type InventoryAlertDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  InventoryAlertColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// InventoryAlertColumns defines and stores column names for the table inventory_alert.
type InventoryAlertColumns struct {
	Id                 string // 预警ID
	Name               string // 预警名称
	Type               string // 预警类型(low_stock,over_stock,expiry_stock,abnormal,safety_stock)
	Level              string // 预警级别(info,warning,error,critical)
	ProductId          string // 商品ID
	SkuId              string // SKU ID
	WarehouseId        string // 仓库ID
	TriggerCondition   string // 触发条件(less_than,less_equal,greater_than,greater_equal,equal)
	ThresholdValue     string // 阈值
	NotificationMethod string // 通知方式(JSON数组)
	IsActive           string // 是否启用
	Status             string // 状态:80=启用,20=禁用,30=待处理,40=已解决,50=已忽略
	LastTriggeredAt    string // 最后触发时间
	TriggerCount       string // 触发次数
	Description        string // 预警描述
	CreatedBy          string // 创建人ID
	UpdatedBy          string // 更新人ID
	IsDeleted          string // 是否删除
	DeletedBy          string // 删除人ID
	DeletedAt          string // 删除时间
	CreatedAt          string // 创建时间
	UpdatedAt          string // 更新时间
}

// inventoryAlertColumns holds the columns for the table inventory_alert.
var inventoryAlertColumns = InventoryAlertColumns{
	Id:                 "id",
	Name:               "name",
	Type:               "type",
	Level:              "level",
	ProductId:          "product_id",
	SkuId:              "sku_id",
	WarehouseId:        "warehouse_id",
	TriggerCondition:   "trigger_condition",
	ThresholdValue:     "threshold_value",
	NotificationMethod: "notification_method",
	IsActive:           "is_active",
	Status:             "status",
	LastTriggeredAt:    "last_triggered_at",
	TriggerCount:       "trigger_count",
	Description:        "description",
	CreatedBy:          "created_by",
	UpdatedBy:          "updated_by",
	IsDeleted:          "is_deleted",
	DeletedBy:          "deleted_by",
	DeletedAt:          "deleted_at",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
}

// NewInventoryAlertDao creates and returns a new DAO object for table data access.
func NewInventoryAlertDao(handlers ...gdb.ModelHandler) *InventoryAlertDao {
	return &InventoryAlertDao{
		group:    "default",
		table:    "inventory_alert",
		columns:  inventoryAlertColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *InventoryAlertDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *InventoryAlertDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *InventoryAlertDao) Columns() InventoryAlertColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *InventoryAlertDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *InventoryAlertDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *InventoryAlertDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
