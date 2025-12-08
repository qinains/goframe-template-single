// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// RefundRequest is the golang structure for table refund_request.
type RefundRequest struct {
	Id                  uint64    `json:"id"                  orm:"id"                   description:"退款申请ID"`                                         // 退款申请ID
	RefundNo            string    `json:"refundNo"            orm:"refund_no"            description:"退款单号"`                                           // 退款单号
	OrderId             uint64    `json:"orderId"             orm:"order_id"             description:"订单ID"`                                           // 订单ID
	UserId              uint64    `json:"userId"              orm:"user_id"              description:"用户ID"`                                           // 用户ID
	PaymentId           uint64    `json:"paymentId"           orm:"payment_id"           description:"原支付记录ID"`                                        // 原支付记录ID
	RefundAmount        float64   `json:"refundAmount"        orm:"refund_amount"        description:"退款金额"`                                           // 退款金额
	RefundReason        string    `json:"refundReason"        orm:"refund_reason"        description:"退款原因"`                                           // 退款原因
	RefundType          string    `json:"refundType"          orm:"refund_type"          description:"退款类型:full=全额退款,partial=部分退款"`                    // 退款类型:full=全额退款,partial=部分退款
	Description         string    `json:"description"         orm:"description"          description:"退款描述"`                                           // 退款描述
	RefundItems         string    `json:"refundItems"         orm:"refund_items"         description:"退款商品列表(JSON格式)"`                                 // 退款商品列表(JSON格式)
	Status              int       `json:"status"              orm:"status"               description:"退款状态:10=待审核,20=已同意,30=已拒绝,40=处理中,50=已完成,60=已取消"` // 退款状态:10=待审核,20=已同意,30=已拒绝,40=处理中,50=已完成,60=已取消
	ProcessorId         uint64    `json:"processorId"         orm:"processor_id"         description:"处理人ID"`                                          // 处理人ID
	ProcessRemark       string    `json:"processRemark"       orm:"process_remark"       description:"处理备注"`                                           // 处理备注
	RefundMethod        string    `json:"refundMethod"        orm:"refund_method"        description:"退款方式:original=原路退回,balance=退到余额,bank=银行转账"`      // 退款方式:original=原路退回,balance=退到余额,bank=银行转账
	RefundAccountInfo   string    `json:"refundAccountInfo"   orm:"refund_account_info"  description:"退款账户信息(JSON格式)"`                                 // 退款账户信息(JSON格式)
	AppliedAt           time.Time `json:"appliedAt"           orm:"applied_at"           description:"申请时间"`                                           // 申请时间
	ProcessedAt         time.Time `json:"processedAt"         orm:"processed_at"         description:"处理时间"`                                           // 处理时间
	CompletedAt         time.Time `json:"completedAt"         orm:"completed_at"         description:"完成时间"`                                           // 完成时间
	RejectedAt          time.Time `json:"rejectedAt"          orm:"rejected_at"          description:"拒绝时间"`                                           // 拒绝时间
	EvidenceImages      string    `json:"evidenceImages"      orm:"evidence_images"      description:"证据图片(JSON数组)"`                                   // 证据图片(JSON数组)
	EvidenceDescription string    `json:"evidenceDescription" orm:"evidence_description" description:"证据描述"`                                           // 证据描述
	CreatedAt           time.Time `json:"createdAt"           orm:"created_at"           description:"创建时间"`                                           // 创建时间
	UpdatedAt           time.Time `json:"updatedAt"           orm:"updated_at"           description:"更新时间"`                                           // 更新时间
	DeletedAt           time.Time `json:"deletedAt"           orm:"deleted_at"           description:"删除时间"`                                           // 删除时间
}
