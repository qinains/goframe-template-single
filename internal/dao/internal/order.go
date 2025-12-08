// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderDao is the data access object for the table order.
type OrderDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderColumns       // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderColumns defines and stores column names for the table order.
type OrderColumns struct {
	Id              string // 订单ID
	OrderNo         string // 订单号
	UserId          string // 用户ID
	BusinessType    string // 业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具
	OrderType       string // 订单类型:normal=普通订单,prescription=预售订单,custom=定制订单
	Subtotal        string // 商品小计
	ShippingFee     string // 运费
	TaxAmount       string // 税费
	DiscountAmount  string // 优惠金额
	TotalAmount     string // 订单总金额
	PaidAmount      string // 已付金额
	Currency        string // 货币单位
	ReceiverName    string // 收货人姓名
	ReceiverPhone   string // 收货人电话
	ReceiverAddress string // 收货地址(JSON格式)
	InvoiceType     string // 发票类型:none=不开发票,personal=个人发票,company=企业发票
	InvoiceInfo     string // 发票信息(JSON格式)
	BuyerRemark     string // 买家备注
	SellerRemark    string // 卖家备注
	ConfirmAt       string // 确认时间
	PaymentAt       string // 支付时间
	ShippingAt      string // 发货时间
	CompletionAt    string // 完成时间
	CancelAt        string // 取消时间
	RefundAt        string // 退款时间
	Status          string // 订单状态:10=待付款,20=已付款,30=已发货,40=已送达,50=已完成,99=已取消,98=已退款
	PaymentStatus   string // 支付状态:10=未支付,20=支付中,30=已支付,40=支付失败,50=已退款
	ShippingStatus  string // 物流状态:10=未发货,20=已发货,30=运输中,40=已送达,50=已退回
	Source          string // 订单来源:web=网页,mobile=手机端,app=应用,api=接口
	ClientIp        string // 客户端IP
	ExpiresAt       string // 订单过期时间
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
	DeletedAt       string // 删除时间
}

// orderColumns holds the columns for the table order.
var orderColumns = OrderColumns{
	Id:              "id",
	OrderNo:         "order_no",
	UserId:          "user_id",
	BusinessType:    "business_type",
	OrderType:       "order_type",
	Subtotal:        "subtotal",
	ShippingFee:     "shipping_fee",
	TaxAmount:       "tax_amount",
	DiscountAmount:  "discount_amount",
	TotalAmount:     "total_amount",
	PaidAmount:      "paid_amount",
	Currency:        "currency",
	ReceiverName:    "receiver_name",
	ReceiverPhone:   "receiver_phone",
	ReceiverAddress: "receiver_address",
	InvoiceType:     "invoice_type",
	InvoiceInfo:     "invoice_info",
	BuyerRemark:     "buyer_remark",
	SellerRemark:    "seller_remark",
	ConfirmAt:       "confirm_at",
	PaymentAt:       "payment_at",
	ShippingAt:      "shipping_at",
	CompletionAt:    "completion_at",
	CancelAt:        "cancel_at",
	RefundAt:        "refund_at",
	Status:          "status",
	PaymentStatus:   "payment_status",
	ShippingStatus:  "shipping_status",
	Source:          "source",
	ClientIp:        "client_ip",
	ExpiresAt:       "expires_at",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
}

// NewOrderDao creates and returns a new DAO object for table data access.
func NewOrderDao(handlers ...gdb.ModelHandler) *OrderDao {
	return &OrderDao{
		group:    "default",
		table:    "order",
		columns:  orderColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderDao) Columns() OrderColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
