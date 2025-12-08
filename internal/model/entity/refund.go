// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Refund is the golang structure for table refund.
type Refund struct {
	Id                 uint64    `json:"id"                 orm:"id"                    description:"退款记录ID"`                             // 退款记录ID
	RefundNo           string    `json:"refundNo"           orm:"refund_no"             description:"退款流水号"`                              // 退款流水号
	RefundRequestId    uint64    `json:"refundRequestId"    orm:"refund_request_id"     description:"退款申请ID"`                             // 退款申请ID
	PaymentId          uint64    `json:"paymentId"          orm:"payment_id"            description:"原支付记录ID"`                            // 原支付记录ID
	UserId             uint64    `json:"userId"             orm:"user_id"               description:"用户ID"`                               // 用户ID
	Amount             float64   `json:"amount"             orm:"amount"                description:"退款金额"`                               // 退款金额
	Currency           string    `json:"currency"           orm:"currency"              description:"货币单位"`                               // 货币单位
	ExchangeRate       float64   `json:"exchangeRate"       orm:"exchange_rate"         description:"汇率"`                                 // 汇率
	ThirdPartyRefundNo string    `json:"thirdPartyRefundNo" orm:"third_party_refund_no" description:"第三方退款单号"`                            // 第三方退款单号
	ThirdPartyResponse string    `json:"thirdPartyResponse" orm:"third_party_response"  description:"第三方退款响应(JSON格式)"`                    // 第三方退款响应(JSON格式)
	Status             int       `json:"status"             orm:"status"                description:"退款状态:10=待退款,20=退款中,30=退款成功,40=退款失败"` // 退款状态:10=待退款,20=退款中,30=退款成功,40=退款失败
	FailureReason      string    `json:"failureReason"      orm:"failure_reason"        description:"失败原因"`                               // 失败原因
	RefundedAt         time.Time `json:"refundedAt"         orm:"refunded_at"           description:"退款成功时间"`                             // 退款成功时间
	FailedAt           time.Time `json:"failedAt"           orm:"failed_at"             description:"退款失败时间"`                             // 退款失败时间
	RefundDetails      string    `json:"refundDetails"      orm:"refund_details"        description:"退款详情(JSON格式)"`                       // 退款详情(JSON格式)
	CreatedAt          time.Time `json:"createdAt"          orm:"created_at"            description:"创建时间"`                               // 创建时间
	UpdatedAt          time.Time `json:"updatedAt"          orm:"updated_at"            description:"更新时间"`                               // 更新时间
	DeletedAt          time.Time `json:"deletedAt"          orm:"deleted_at"            description:"删除时间"`                               // 删除时间
}
