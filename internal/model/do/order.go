// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Order is the golang structure of table order for DAO operations like Where/Data.
type Order struct {
	g.Meta          `orm:"table:order, do:true"`
	Id              any // 订单ID
	OrderNo         any // 订单号
	UserId          any // 用户ID
	BusinessType    any // 业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具
	OrderType       any // 订单类型:normal=普通订单,prescription=预售订单,custom=定制订单
	Subtotal        any // 商品小计
	ShippingFee     any // 运费
	TaxAmount       any // 税费
	DiscountAmount  any // 优惠金额
	TotalAmount     any // 订单总金额
	PaidAmount      any // 已付金额
	Currency        any // 货币单位
	ReceiverName    any // 收货人姓名
	ReceiverPhone   any // 收货人电话
	ReceiverAddress any // 收货地址(JSON格式)
	InvoiceType     any // 发票类型:none=不开发票,personal=个人发票,company=企业发票
	InvoiceInfo     any // 发票信息(JSON格式)
	BuyerRemark     any // 买家备注
	SellerRemark    any // 卖家备注
	ConfirmAt       any // 确认时间
	PaymentAt       any // 支付时间
	ShippingAt      any // 发货时间
	CompletionAt    any // 完成时间
	CancelAt        any // 取消时间
	RefundAt        any // 退款时间
	Status          any // 订单状态:10=待付款,20=已付款,30=已发货,40=已送达,50=已完成,99=已取消,98=已退款
	PaymentStatus   any // 支付状态:10=未支付,20=支付中,30=已支付,40=支付失败,50=已退款
	ShippingStatus  any // 物流状态:10=未发货,20=已发货,30=运输中,40=已送达,50=已退回
	Source          any // 订单来源:web=网页,mobile=手机端,app=应用,api=接口
	ClientIp        any // 客户端IP
	ExpiresAt       any // 订单过期时间
	CreatedAt       any // 创建时间
	UpdatedAt       any // 更新时间
	DeletedAt       any // 删除时间
}
