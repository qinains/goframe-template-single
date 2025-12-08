// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// GroupBuyParticipantDao is the data access object for the table group_buy_participant.
type GroupBuyParticipantDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  GroupBuyParticipantColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// GroupBuyParticipantColumns defines and stores column names for the table group_buy_participant.
type GroupBuyParticipantColumns struct {
	Id             string // 参与记录ID
	GroupBuyId     string // 拼团活动ID
	UserId         string // 用户ID
	OrderId        string // 订单ID
	GroupPrice     string // 拼团价格
	OriginalPrice  string // 原价
	DiscountAmount string // 优惠金额
	JoinedAt       string // 参与时间
	PaymentAt      string // 支付时间
	CompleteAt     string // 完成时间
	Status         string // 状态:10=待支付,20=已支付,30=拼团成功,40=拼团失败,50=已取消
	Remark         string // 备注
	CreatedAt      string // 创建时间
	UpdatedAt      string // 更新时间
	DeletedAt      string // 删除时间
}

// groupBuyParticipantColumns holds the columns for the table group_buy_participant.
var groupBuyParticipantColumns = GroupBuyParticipantColumns{
	Id:             "id",
	GroupBuyId:     "group_buy_id",
	UserId:         "user_id",
	OrderId:        "order_id",
	GroupPrice:     "group_price",
	OriginalPrice:  "original_price",
	DiscountAmount: "discount_amount",
	JoinedAt:       "joined_at",
	PaymentAt:      "payment_at",
	CompleteAt:     "complete_at",
	Status:         "status",
	Remark:         "remark",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
	DeletedAt:      "deleted_at",
}

// NewGroupBuyParticipantDao creates and returns a new DAO object for table data access.
func NewGroupBuyParticipantDao(handlers ...gdb.ModelHandler) *GroupBuyParticipantDao {
	return &GroupBuyParticipantDao{
		group:    "default",
		table:    "group_buy_participant",
		columns:  groupBuyParticipantColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *GroupBuyParticipantDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *GroupBuyParticipantDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *GroupBuyParticipantDao) Columns() GroupBuyParticipantColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *GroupBuyParticipantDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *GroupBuyParticipantDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *GroupBuyParticipantDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
