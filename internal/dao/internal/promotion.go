// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PromotionDao is the data access object for the table promotion.
type PromotionDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  PromotionColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// PromotionColumns defines and stores column names for the table promotion.
type PromotionColumns struct {
	Id          string // 促销活动ID
	Name        string // 促销活动名称
	Type        string // 促销类型(discount,flash_sale,bargain,group_buy,gift,coupon)
	Status      string // 状态:10=草稿,20=启用,30=暂停,40=过期,99=取消
	Description string // 促销描述
	StartAt     string // 开始时间
	EndAt       string // 结束时间
	Priority    string // 优先级
	IsActive    string // 是否启用
	Config      string // 促销配置(JSON)
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 删除时间
}

// promotionColumns holds the columns for the table promotion.
var promotionColumns = PromotionColumns{
	Id:          "id",
	Name:        "name",
	Type:        "type",
	Status:      "status",
	Description: "description",
	StartAt:     "start_at",
	EndAt:       "end_at",
	Priority:    "priority",
	IsActive:    "is_active",
	Config:      "config",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewPromotionDao creates and returns a new DAO object for table data access.
func NewPromotionDao(handlers ...gdb.ModelHandler) *PromotionDao {
	return &PromotionDao{
		group:    "default",
		table:    "promotion",
		columns:  promotionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PromotionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PromotionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PromotionDao) Columns() PromotionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PromotionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PromotionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PromotionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
