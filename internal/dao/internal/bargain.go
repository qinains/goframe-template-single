// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BargainDao is the data access object for the table bargain.
type BargainDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  BargainColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// BargainColumns defines and stores column names for the table bargain.
type BargainColumns struct {
	Id              string // 砍价活动ID
	PromotionId     string // 促销活动ID
	ProductId       string // 商品ID
	SkuId           string // SKU ID
	OriginalPrice   string // 原价
	CurrentPrice    string // 当前价格
	BottomPrice     string // 底价
	BargainCount    string // 砍价次数
	MaxBargainCount string // 最大砍价次数
	UserLimit       string // 用户限制
	StartAt         string // 开始时间
	EndAt           string // 结束时间
	Status          string // 状态:10=草稿,20=进行中,30=已结束
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
	DeletedAt       string // 删除时间
}

// bargainColumns holds the columns for the table bargain.
var bargainColumns = BargainColumns{
	Id:              "id",
	PromotionId:     "promotion_id",
	ProductId:       "product_id",
	SkuId:           "sku_id",
	OriginalPrice:   "original_price",
	CurrentPrice:    "current_price",
	BottomPrice:     "bottom_price",
	BargainCount:    "bargain_count",
	MaxBargainCount: "max_bargain_count",
	UserLimit:       "user_limit",
	StartAt:         "start_at",
	EndAt:           "end_at",
	Status:          "status",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
}

// NewBargainDao creates and returns a new DAO object for table data access.
func NewBargainDao(handlers ...gdb.ModelHandler) *BargainDao {
	return &BargainDao{
		group:    "default",
		table:    "bargain",
		columns:  bargainColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *BargainDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *BargainDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *BargainDao) Columns() BargainColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *BargainDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *BargainDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *BargainDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
