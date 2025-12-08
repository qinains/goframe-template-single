// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RefundRequestDao is the data access object for the table refund_request.
type RefundRequestDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  RefundRequestColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// RefundRequestColumns defines and stores column names for the table refund_request.
type RefundRequestColumns struct {
	Id                  string // 退款申请ID
	RefundNo            string // 退款单号
	OrderId             string // 订单ID
	UserId              string // 用户ID
	PaymentId           string // 原支付记录ID
	RefundAmount        string // 退款金额
	RefundReason        string // 退款原因
	RefundType          string // 退款类型:full=全额退款,partial=部分退款
	Description         string // 退款描述
	RefundItems         string // 退款商品列表(JSON格式)
	Status              string // 退款状态:10=待审核,20=已同意,30=已拒绝,40=处理中,50=已完成,60=已取消
	ProcessorId         string // 处理人ID
	ProcessRemark       string // 处理备注
	RefundMethod        string // 退款方式:original=原路退回,balance=退到余额,bank=银行转账
	RefundAccountInfo   string // 退款账户信息(JSON格式)
	AppliedAt           string // 申请时间
	ProcessedAt         string // 处理时间
	CompletedAt         string // 完成时间
	RejectedAt          string // 拒绝时间
	EvidenceImages      string // 证据图片(JSON数组)
	EvidenceDescription string // 证据描述
	CreatedAt           string // 创建时间
	UpdatedAt           string // 更新时间
	DeletedAt           string // 删除时间
}

// refundRequestColumns holds the columns for the table refund_request.
var refundRequestColumns = RefundRequestColumns{
	Id:                  "id",
	RefundNo:            "refund_no",
	OrderId:             "order_id",
	UserId:              "user_id",
	PaymentId:           "payment_id",
	RefundAmount:        "refund_amount",
	RefundReason:        "refund_reason",
	RefundType:          "refund_type",
	Description:         "description",
	RefundItems:         "refund_items",
	Status:              "status",
	ProcessorId:         "processor_id",
	ProcessRemark:       "process_remark",
	RefundMethod:        "refund_method",
	RefundAccountInfo:   "refund_account_info",
	AppliedAt:           "applied_at",
	ProcessedAt:         "processed_at",
	CompletedAt:         "completed_at",
	RejectedAt:          "rejected_at",
	EvidenceImages:      "evidence_images",
	EvidenceDescription: "evidence_description",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
	DeletedAt:           "deleted_at",
}

// NewRefundRequestDao creates and returns a new DAO object for table data access.
func NewRefundRequestDao(handlers ...gdb.ModelHandler) *RefundRequestDao {
	return &RefundRequestDao{
		group:    "default",
		table:    "refund_request",
		columns:  refundRequestColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *RefundRequestDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *RefundRequestDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *RefundRequestDao) Columns() RefundRequestColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *RefundRequestDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *RefundRequestDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *RefundRequestDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
