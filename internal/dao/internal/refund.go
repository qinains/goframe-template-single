// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RefundDao is the data access object for the table refund.
type RefundDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  RefundColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// RefundColumns defines and stores column names for the table refund.
type RefundColumns struct {
	Id                 string // 退款记录ID
	RefundNo           string // 退款流水号
	RefundRequestId    string // 退款申请ID
	PaymentId          string // 原支付记录ID
	UserId             string // 用户ID
	Amount             string // 退款金额
	Currency           string // 货币单位
	ExchangeRate       string // 汇率
	ThirdPartyRefundNo string // 第三方退款单号
	ThirdPartyResponse string // 第三方退款响应(JSON格式)
	Status             string // 退款状态:10=待退款,20=退款中,30=退款成功,40=退款失败
	FailureReason      string // 失败原因
	RefundedAt         string // 退款成功时间
	FailedAt           string // 退款失败时间
	RefundDetails      string // 退款详情(JSON格式)
	CreatedAt          string // 创建时间
	UpdatedAt          string // 更新时间
	DeletedAt          string // 删除时间
}

// refundColumns holds the columns for the table refund.
var refundColumns = RefundColumns{
	Id:                 "id",
	RefundNo:           "refund_no",
	RefundRequestId:    "refund_request_id",
	PaymentId:          "payment_id",
	UserId:             "user_id",
	Amount:             "amount",
	Currency:           "currency",
	ExchangeRate:       "exchange_rate",
	ThirdPartyRefundNo: "third_party_refund_no",
	ThirdPartyResponse: "third_party_response",
	Status:             "status",
	FailureReason:      "failure_reason",
	RefundedAt:         "refunded_at",
	FailedAt:           "failed_at",
	RefundDetails:      "refund_details",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
	DeletedAt:          "deleted_at",
}

// NewRefundDao creates and returns a new DAO object for table data access.
func NewRefundDao(handlers ...gdb.ModelHandler) *RefundDao {
	return &RefundDao{
		group:    "default",
		table:    "refund",
		columns:  refundColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *RefundDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *RefundDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *RefundDao) Columns() RefundColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *RefundDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *RefundDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *RefundDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
