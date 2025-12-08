// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Payment is the golang structure of table payment for DAO operations like Where/Data.
type Payment struct {
	g.Meta             `orm:"table:payment, do:true"`
	Id                 any // 支付记录ID
	PaymentNo          any // 支付流水号
	OrderId            any // 订单ID
	UserId             any // 用户ID
	PaymentMethodId    any // 支付方式ID
	Amount             any // 支付金额
	Currency           any // 货币单位
	ExchangeRate       any // 汇率
	ThirdPartyTradeNo  any // 第三方交易号
	ThirdPartyResponse any // 第三方支付响应(JSON格式)
	Status             any // 支付状态:10=待支付,20=处理中,30=支付成功,40=支付失败,50=已取消,60=已退款
	FailureReason      any // 失败原因
	PaymentDetails     any // 支付详情(JSON格式)
	ClientIp           any // 客户端IP
	UserAgent          any // 用户代理
	PaidAt             any // 支付成功时间
	FailedAt           any // 支付失败时间
	ExpiresAt          any // 支付过期时间
	CreatedAt          any // 创建时间
	UpdatedAt          any // 更新时间
	DeletedAt          any // 删除时间
}
