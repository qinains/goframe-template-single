// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PaymentDao is the data access object for the table payment.
type PaymentDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  PaymentColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// PaymentColumns defines and stores column names for the table payment.
type PaymentColumns struct {
	Id                 string // 支付记录ID
	PaymentNo          string // 支付流水号
	OrderId            string // 订单ID
	UserId             string // 用户ID
	PaymentMethodId    string // 支付方式ID
	Amount             string // 支付金额
	Currency           string // 货币单位
	ExchangeRate       string // 汇率
	ThirdPartyTradeNo  string // 第三方交易号
	ThirdPartyResponse string // 第三方支付响应(JSON格式)
	Status             string // 支付状态:10=待支付,20=处理中,30=支付成功,40=支付失败,50=已取消,60=已退款
	FailureReason      string // 失败原因
	PaymentDetails     string // 支付详情(JSON格式)
	ClientIp           string // 客户端IP
	UserAgent          string // 用户代理
	PaidAt             string // 支付成功时间
	FailedAt           string // 支付失败时间
	ExpiresAt          string // 支付过期时间
	CreatedAt          string // 创建时间
	UpdatedAt          string // 更新时间
	DeletedAt          string // 删除时间
}

// paymentColumns holds the columns for the table payment.
var paymentColumns = PaymentColumns{
	Id:                 "id",
	PaymentNo:          "payment_no",
	OrderId:            "order_id",
	UserId:             "user_id",
	PaymentMethodId:    "payment_method_id",
	Amount:             "amount",
	Currency:           "currency",
	ExchangeRate:       "exchange_rate",
	ThirdPartyTradeNo:  "third_party_trade_no",
	ThirdPartyResponse: "third_party_response",
	Status:             "status",
	FailureReason:      "failure_reason",
	PaymentDetails:     "payment_details",
	ClientIp:           "client_ip",
	UserAgent:          "user_agent",
	PaidAt:             "paid_at",
	FailedAt:           "failed_at",
	ExpiresAt:          "expires_at",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
	DeletedAt:          "deleted_at",
}

// NewPaymentDao creates and returns a new DAO object for table data access.
func NewPaymentDao(handlers ...gdb.ModelHandler) *PaymentDao {
	return &PaymentDao{
		group:    "default",
		table:    "payment",
		columns:  paymentColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PaymentDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PaymentDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PaymentDao) Columns() PaymentColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PaymentDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PaymentDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PaymentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
