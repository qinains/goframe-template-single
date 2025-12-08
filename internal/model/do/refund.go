// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Refund is the golang structure of table refund for DAO operations like Where/Data.
type Refund struct {
	g.Meta             `orm:"table:refund, do:true"`
	Id                 any // 退款记录ID
	RefundNo           any // 退款流水号
	RefundRequestId    any // 退款申请ID
	PaymentId          any // 原支付记录ID
	UserId             any // 用户ID
	Amount             any // 退款金额
	Currency           any // 货币单位
	ExchangeRate       any // 汇率
	ThirdPartyRefundNo any // 第三方退款单号
	ThirdPartyResponse any // 第三方退款响应(JSON格式)
	Status             any // 退款状态:10=待退款,20=退款中,30=退款成功,40=退款失败
	FailureReason      any // 失败原因
	RefundedAt         any // 退款成功时间
	FailedAt           any // 退款失败时间
	RefundDetails      any // 退款详情(JSON格式)
	CreatedAt          any // 创建时间
	UpdatedAt          any // 更新时间
	DeletedAt          any // 删除时间
}
