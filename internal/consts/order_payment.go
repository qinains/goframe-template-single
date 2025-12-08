package consts

// =====================================================
// 订单支付系统状态常量
// =====================================================

// 订单状态常量
type OrderStatus int8

const (
	OrderStatusAll       OrderStatus = 0  // 全部
	OrderStatusPending   OrderStatus = 10 // 待付款
	OrderStatusPaid      OrderStatus = 20 // 已付款
	OrderStatusShipped   OrderStatus = 30 // 已发货
	OrderStatusDelivered OrderStatus = 40 // 已送达
	OrderStatusRefunded  OrderStatus = 60 // 已退款
	OrderStatusCompleted OrderStatus = 80 // 已完成
	OrderStatusCancelled OrderStatus = 99 // 已取消
)

// 支付状态常量
type PaymentStatus int8

const (
	PaymentStatusAll             PaymentStatus = 0  // 全部
	PaymentStatusPending         PaymentStatus = 10 // 待支付
	PaymentStatusProcessing      PaymentStatus = 20 // 支付处理中
	PaymentStatusPaid            PaymentStatus = 30 // 已支付
	PaymentStatusExpired         PaymentStatus = 40 // 已过期
	PaymentStatusPartialRefunded PaymentStatus = 50 // 部分退款
	PaymentStatusRefunded        PaymentStatus = 60 // 已退款
	PaymentStatusSuccess         PaymentStatus = 80 // 支付成功
	PaymentStatusFailed          PaymentStatus = 99 // 支付失败/已取消
)

// 订单物流状态常量
type OrderShippingStatus int8

const (
	OrderShippingStatusAll       OrderShippingStatus = 0  // 全部
	OrderShippingStatusPending   OrderShippingStatus = 10 // 待发货
	OrderShippingStatusShipped   OrderShippingStatus = 20 // 已发货
	OrderShippingStatusDelivered OrderShippingStatus = 30 // 已送达
	OrderShippingStatusFailed    OrderShippingStatus = 60 // 配送失败
	OrderShippingStatusCancelled OrderShippingStatus = 99 // 已取消
)

// 支付状态详细常量
type PaymentDetailedStatus int8

const (
	PaymentDetailedStatusAll        PaymentDetailedStatus = 0  // 全部
	PaymentDetailedStatusPending    PaymentDetailedStatus = 10 // 待支付
	PaymentDetailedStatusProcessing PaymentDetailedStatus = 20 // 处理中
	PaymentDetailedStatusFailed     PaymentDetailedStatus = 40 // 支付失败
	PaymentDetailedStatusSuccess    PaymentDetailedStatus = 80 // 支付成功
	PaymentDetailedStatusCancelled  PaymentDetailedStatus = 99 // 已取消
)

// 物流状态常量
type ShippingStatus int8

const (
	ShippingStatusAll            ShippingStatus = 0  // 全部
	ShippingStatusPending        ShippingStatus = 10 // 待发货
	ShippingStatusShipped        ShippingStatus = 20 // 已发货
	ShippingStatusInTransit      ShippingStatus = 30 // 运输中
	ShippingStatusOutForDelivery ShippingStatus = 40 // 派送中
	ShippingStatusFailed         ShippingStatus = 60 // 配送失败
	ShippingStatusDelivered      ShippingStatus = 80 // 已送达
	ShippingStatusReturned       ShippingStatus = 99 // 已退回
)

// 退款状态常量
type RefundStatus int8

const (
	RefundStatusAll        RefundStatus = 0  // 全部
	RefundStatusPending    RefundStatus = 10 // 待审核
	RefundStatusProcessing RefundStatus = 20 // 处理中
	RefundStatusApproved   RefundStatus = 30 // 已同意
	RefundStatusRejected   RefundStatus = 40 // 已拒绝
	RefundStatusCompleted  RefundStatus = 80 // 已完成
	RefundStatusCancelled  RefundStatus = 99 // 已取消
)

// 退款详细状态常量
type RefundDetailedStatus int8

const (
	RefundDetailedStatusAll        RefundDetailedStatus = 0  // 全部
	RefundDetailedStatusPending    RefundDetailedStatus = 10 // 待退款
	RefundDetailedStatusProcessing RefundDetailedStatus = 20 // 退款中
	RefundDetailedStatusSuccess    RefundDetailedStatus = 80 // 退款成功
	RefundDetailedStatusFailed     RefundDetailedStatus = 40 // 退款失败
	RefundDetailedStatusCancelled  RefundDetailedStatus = 99 // 已取消
)

// 订单来源常量
type OrderSource string

const (
	OrderSourceWeb    OrderSource = "web"    // 网页
	OrderSourceMobile OrderSource = "mobile" // 手机端
	OrderSourceApp    OrderSource = "app"    // 应用
	OrderSourceApi    OrderSource = "api"    // 接口
)

// 退款类型常量
type RefundType string

const (
	RefundTypeFull    RefundType = "full"    // 全额退款
	RefundTypePartial RefundType = "partial" // 部分退款
)

// 退款方式常量
type RefundMethod string

const (
	RefundMethodOriginal RefundMethod = "original" // 原路退回
	RefundMethodBalance  RefundMethod = "balance"  // 退到余额
	RefundMethodBank     RefundMethod = "bank"     // 银行转账
)

// 支付提供商常量
type PaymentProvider string

const (
	PaymentProviderWechat PaymentProvider = "wechat" // 微信支付
	PaymentProviderAlipay PaymentProvider = "alipay" // 支付宝
	PaymentProviderStripe PaymentProvider = "stripe" // Stripe
	PaymentProviderPaypal PaymentProvider = "paypal" // PayPal
)

// 支付方式类型常量
type PaymentMethodType string

const (
	PaymentMethodTypeOnline  PaymentMethodType = "online"  // 在线支付
	PaymentMethodTypeOffline PaymentMethodType = "offline" // 线下支付
)

// 默认时间常量
const (
	DefaultPaymentCacheMinutes       = 60  // 支付记录缓存60分钟
	DefaultOrderCacheMinutes         = 120 // 订单缓存120分钟
	DefaultPaymentMethodCacheMinutes = 240 // 支付方式缓存240分钟
	DefaultPaymentExpireHours        = 2   // 支付过期时间2小时
)

// =====================================================
// 支付状态转换函数
// =====================================================

// GetTradeStatusString 获取交易状态字符串（用于微信支付等第三方接口）
func GetTradeStatusString(status PaymentStatus) string {
	switch status {
	case PaymentStatusPending:
		return "NOTPAY"
	case PaymentStatusProcessing:
		return "USERPAYING"
	case PaymentStatusPaid:
		return "SUCCESS"
	case PaymentStatusSuccess:
		return "SUCCESS"
	case PaymentStatusFailed:
		return "PAYERROR"
	case PaymentStatusExpired:
		return "CLOSED"
	case PaymentStatusRefunded:
		return "REFUND"
	case PaymentStatusPartialRefunded:
		return "REFUND"
	default:
		return "NOTPAY"
	}
}

// GetTradeStatusDesc 获取交易状态描述
func GetTradeStatusDesc(status PaymentStatus) string {
	switch status {
	case PaymentStatusPending:
		return "待支付"
	case PaymentStatusProcessing:
		return "处理中"
	case PaymentStatusSuccess:
		return "支付成功"
	case PaymentStatusPaid:
		return "已支付"
	case PaymentStatusFailed:
		return "支付失败"
	case PaymentStatusRefunded:
		return "已退款"
	case PaymentStatusPartialRefunded:
		return "部分退款"
	case PaymentStatusExpired:
		return "已过期"
	default:
		return "未知状态"
	}
}

// GetTradeStatusDescByString 根据字符串状态获取支付状态描述
func GetTradeStatusDescByString(status string) string {
	switch status {
	case "pending":
		return "待支付"
	case "processing":
		return "处理中"
	case "success":
		return "支付成功"
	case "paid":
		return "已支付"
	case "failed":
		return "支付失败"
	case "cancelled":
		return "已取消"
	case "refunded":
		return "已退款"
	case "partial_refunded":
		return "部分退款"
	case "expired":
		return "已过期"
	case "unpaid":
		return "未支付"
	case "paying":
		return "支付中"
	default:
		return "未知状态"
	}
}

// GetShippingStatusDesc 获取物流状态描述
func GetShippingStatusDesc(status ShippingStatus) string {
	switch status {
	case ShippingStatusPending:
		return "等待发货"
	case ShippingStatusShipped:
		return "已发货"
	case ShippingStatusInTransit:
		return "运输中"
	case ShippingStatusOutForDelivery:
		return "派送中"
	case ShippingStatusDelivered:
		return "已送达"
	case ShippingStatusFailed:
		return "配送失败"
	case ShippingStatusReturned:
		return "已退回"
	default:
		return "未知状态"
	}
}
