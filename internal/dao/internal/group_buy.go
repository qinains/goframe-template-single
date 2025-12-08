// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// GroupBuyDao is the data access object for the table group_buy.
type GroupBuyDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  GroupBuyColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// GroupBuyColumns defines and stores column names for the table group_buy.
type GroupBuyColumns struct {
	Id            string // 拼团活动ID
	PromotionId   string // 促销活动ID
	ProductId     string // 商品ID
	SkuId         string // SKU ID
	OriginalPrice string // 原价
	GroupPrice    string // 拼团价
	RequiredCount string // 所需人数
	CurrentCount  string // 当前人数
	MaxGroups     string // 最大成团数
	StartAt       string // 开始时间
	EndAt         string // 结束时间
	Status        string // 状态:10=草稿,20=进行中,30=已结束
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	DeletedAt     string // 删除时间
}

// groupBuyColumns holds the columns for the table group_buy.
var groupBuyColumns = GroupBuyColumns{
	Id:            "id",
	PromotionId:   "promotion_id",
	ProductId:     "product_id",
	SkuId:         "sku_id",
	OriginalPrice: "original_price",
	GroupPrice:    "group_price",
	RequiredCount: "required_count",
	CurrentCount:  "current_count",
	MaxGroups:     "max_groups",
	StartAt:       "start_at",
	EndAt:         "end_at",
	Status:        "status",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	DeletedAt:     "deleted_at",
}

// NewGroupBuyDao creates and returns a new DAO object for table data access.
func NewGroupBuyDao(handlers ...gdb.ModelHandler) *GroupBuyDao {
	return &GroupBuyDao{
		group:    "default",
		table:    "group_buy",
		columns:  groupBuyColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *GroupBuyDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *GroupBuyDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *GroupBuyDao) Columns() GroupBuyColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *GroupBuyDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *GroupBuyDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *GroupBuyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
