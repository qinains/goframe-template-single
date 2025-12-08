// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// RefundRequest is the golang structure of table refund_request for DAO operations like Where/Data.
type RefundRequest struct {
	g.Meta              `orm:"table:refund_request, do:true"`
	Id                  any // 退款申请ID
	RefundNo            any // 退款单号
	OrderId             any // 订单ID
	UserId              any // 用户ID
	PaymentId           any // 原支付记录ID
	RefundAmount        any // 退款金额
	RefundReason        any // 退款原因
	RefundType          any // 退款类型:full=全额退款,partial=部分退款
	Description         any // 退款描述
	RefundItems         any // 退款商品列表(JSON格式)
	Status              any // 退款状态:10=待审核,20=已同意,30=已拒绝,40=处理中,50=已完成,60=已取消
	ProcessorId         any // 处理人ID
	ProcessRemark       any // 处理备注
	RefundMethod        any // 退款方式:original=原路退回,balance=退到余额,bank=银行转账
	RefundAccountInfo   any // 退款账户信息(JSON格式)
	AppliedAt           any // 申请时间
	ProcessedAt         any // 处理时间
	CompletedAt         any // 完成时间
	RejectedAt          any // 拒绝时间
	EvidenceImages      any // 证据图片(JSON数组)
	EvidenceDescription any // 证据描述
	CreatedAt           any // 创建时间
	UpdatedAt           any // 更新时间
	DeletedAt           any // 删除时间
}
