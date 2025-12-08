// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Payment is the golang structure for table payment.
type Payment struct {
	Id                 uint64    `json:"id"                 orm:"id"                   description:"支付记录ID"`                                           // 支付记录ID
	PaymentNo          string    `json:"paymentNo"          orm:"payment_no"           description:"支付流水号"`                                            // 支付流水号
	OrderId            uint64    `json:"orderId"            orm:"order_id"             description:"订单ID"`                                             // 订单ID
	UserId             uint64    `json:"userId"             orm:"user_id"              description:"用户ID"`                                             // 用户ID
	PaymentMethodId    uint64    `json:"paymentMethodId"    orm:"payment_method_id"    description:"支付方式ID"`                                           // 支付方式ID
	Amount             float64   `json:"amount"             orm:"amount"               description:"支付金额"`                                             // 支付金额
	Currency           string    `json:"currency"           orm:"currency"             description:"货币单位"`                                             // 货币单位
	ExchangeRate       float64   `json:"exchangeRate"       orm:"exchange_rate"        description:"汇率"`                                               // 汇率
	ThirdPartyTradeNo  string    `json:"thirdPartyTradeNo"  orm:"third_party_trade_no" description:"第三方交易号"`                                           // 第三方交易号
	ThirdPartyResponse string    `json:"thirdPartyResponse" orm:"third_party_response" description:"第三方支付响应(JSON格式)"`                                  // 第三方支付响应(JSON格式)
	Status             int       `json:"status"             orm:"status"               description:"支付状态:10=待支付,20=处理中,30=支付成功,40=支付失败,50=已取消,60=已退款"` // 支付状态:10=待支付,20=处理中,30=支付成功,40=支付失败,50=已取消,60=已退款
	FailureReason      string    `json:"failureReason"      orm:"failure_reason"       description:"失败原因"`                                             // 失败原因
	PaymentDetails     string    `json:"paymentDetails"     orm:"payment_details"      description:"支付详情(JSON格式)"`                                     // 支付详情(JSON格式)
	ClientIp           string    `json:"clientIp"           orm:"client_ip"            description:"客户端IP"`                                            // 客户端IP
	UserAgent          string    `json:"userAgent"          orm:"user_agent"           description:"用户代理"`                                             // 用户代理
	PaidAt             time.Time `json:"paidAt"             orm:"paid_at"              description:"支付成功时间"`                                           // 支付成功时间
	FailedAt           time.Time `json:"failedAt"           orm:"failed_at"            description:"支付失败时间"`                                           // 支付失败时间
	ExpiresAt          time.Time `json:"expiresAt"          orm:"expires_at"           description:"支付过期时间"`                                           // 支付过期时间
	CreatedAt          time.Time `json:"createdAt"          orm:"created_at"           description:"创建时间"`                                             // 创建时间
	UpdatedAt          time.Time `json:"updatedAt"          orm:"updated_at"           description:"更新时间"`                                             // 更新时间
	DeletedAt          time.Time `json:"deletedAt"          orm:"deleted_at"           description:"删除时间"`                                             // 删除时间
}
