// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Order is the golang structure for table order.
type Order struct {
	Id              uint64    `json:"id"              orm:"id"               description:"订单ID"`                                                          // 订单ID
	OrderNo         string    `json:"orderNo"         orm:"order_no"         description:"订单号"`                                                           // 订单号
	UserId          uint64    `json:"userId"          orm:"user_id"          description:"用户ID"`                                                          // 用户ID
	BusinessType    string    `json:"businessType"    orm:"business_type"    description:"业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具"` // 业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具
	OrderType       string    `json:"orderType"       orm:"order_type"       description:"订单类型:normal=普通订单,prescription=预售订单,custom=定制订单"`                // 订单类型:normal=普通订单,prescription=预售订单,custom=定制订单
	Subtotal        float64   `json:"subtotal"        orm:"subtotal"         description:"商品小计"`                                                          // 商品小计
	ShippingFee     float64   `json:"shippingFee"     orm:"shipping_fee"     description:"运费"`                                                            // 运费
	TaxAmount       float64   `json:"taxAmount"       orm:"tax_amount"       description:"税费"`                                                            // 税费
	DiscountAmount  float64   `json:"discountAmount"  orm:"discount_amount"  description:"优惠金额"`                                                          // 优惠金额
	TotalAmount     float64   `json:"totalAmount"     orm:"total_amount"     description:"订单总金额"`                                                         // 订单总金额
	PaidAmount      float64   `json:"paidAmount"      orm:"paid_amount"      description:"已付金额"`                                                          // 已付金额
	Currency        string    `json:"currency"        orm:"currency"         description:"货币单位"`                                                          // 货币单位
	ReceiverName    string    `json:"receiverName"    orm:"receiver_name"    description:"收货人姓名"`                                                         // 收货人姓名
	ReceiverPhone   string    `json:"receiverPhone"   orm:"receiver_phone"   description:"收货人电话"`                                                         // 收货人电话
	ReceiverAddress string    `json:"receiverAddress" orm:"receiver_address" description:"收货地址(JSON格式)"`                                                  // 收货地址(JSON格式)
	InvoiceType     string    `json:"invoiceType"     orm:"invoice_type"     description:"发票类型:none=不开发票,personal=个人发票,company=企业发票"`                     // 发票类型:none=不开发票,personal=个人发票,company=企业发票
	InvoiceInfo     string    `json:"invoiceInfo"     orm:"invoice_info"     description:"发票信息(JSON格式)"`                                                  // 发票信息(JSON格式)
	BuyerRemark     string    `json:"buyerRemark"     orm:"buyer_remark"     description:"买家备注"`                                                          // 买家备注
	SellerRemark    string    `json:"sellerRemark"    orm:"seller_remark"    description:"卖家备注"`                                                          // 卖家备注
	ConfirmAt       time.Time `json:"confirmAt"       orm:"confirm_at"       description:"确认时间"`                                                          // 确认时间
	PaymentAt       time.Time `json:"paymentAt"       orm:"payment_at"       description:"支付时间"`                                                          // 支付时间
	ShippingAt      time.Time `json:"shippingAt"      orm:"shipping_at"      description:"发货时间"`                                                          // 发货时间
	CompletionAt    time.Time `json:"completionAt"    orm:"completion_at"    description:"完成时间"`                                                          // 完成时间
	CancelAt        time.Time `json:"cancelAt"        orm:"cancel_at"        description:"取消时间"`                                                          // 取消时间
	RefundAt        time.Time `json:"refundAt"        orm:"refund_at"        description:"退款时间"`                                                          // 退款时间
	Status          int       `json:"status"          orm:"status"           description:"订单状态:10=待付款,20=已付款,30=已发货,40=已送达,50=已完成,99=已取消,98=已退款"`         // 订单状态:10=待付款,20=已付款,30=已发货,40=已送达,50=已完成,99=已取消,98=已退款
	PaymentStatus   int       `json:"paymentStatus"   orm:"payment_status"   description:"支付状态:10=未支付,20=支付中,30=已支付,40=支付失败,50=已退款"`                      // 支付状态:10=未支付,20=支付中,30=已支付,40=支付失败,50=已退款
	ShippingStatus  int       `json:"shippingStatus"  orm:"shipping_status"  description:"物流状态:10=未发货,20=已发货,30=运输中,40=已送达,50=已退回"`                       // 物流状态:10=未发货,20=已发货,30=运输中,40=已送达,50=已退回
	Source          string    `json:"source"          orm:"source"           description:"订单来源:web=网页,mobile=手机端,app=应用,api=接口"`                          // 订单来源:web=网页,mobile=手机端,app=应用,api=接口
	ClientIp        string    `json:"clientIp"        orm:"client_ip"        description:"客户端IP"`                                                         // 客户端IP
	ExpiresAt       time.Time `json:"expiresAt"       orm:"expires_at"       description:"订单过期时间"`                                                        // 订单过期时间
	CreatedAt       time.Time `json:"createdAt"       orm:"created_at"       description:"创建时间"`                                                          // 创建时间
	UpdatedAt       time.Time `json:"updatedAt"       orm:"updated_at"       description:"更新时间"`                                                          // 更新时间
	DeletedAt       time.Time `json:"deletedAt"       orm:"deleted_at"       description:"删除时间"`                                                          // 删除时间
}
