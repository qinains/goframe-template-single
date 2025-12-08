package model

import (
	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/model/entity"
	"time"
)

// =====================================================
// 退款申请相关模型
// =====================================================

// CreateRefundRequestInput 创建退款申请输入
type CreateRefundRequestInput struct {
	// 基本信息
	OrderId uint64 `json:"orderId" dc:"订单ID" v:"required"`
	UserId  uint64 `json:"userId" dc:"用户ID" v:"required"`

	// 退款信息
	RefundAmount float64           `json:"refundAmount" dc:"退款金额" v:"required|gt:0"`
	RefundReason string            `json:"refundReason" dc:"退款原因" v:"required"`
	RefundType   consts.RefundType `json:"refundType" dc:"退款类型" v:"required|in:full,partial"`
	Description  string            `json:"description" dc:"退款描述"`

	// 商品信息
	RefundItems []RefundItemInput `json:"refundItems" dc:"退款商品列表"`

	// 退款方式
	RefundMethod      consts.RefundMethod `json:"refundMethod" dc:"退款方式"`
	RefundAccountInfo interface{}         `json:"refundAccountInfo" dc:"退款账户信息"`

	// 证据材料
	EvidenceImages      []string `json:"evidenceImages" dc:"证据图片列表"`
	EvidenceDescription string   `json:"evidenceDescription" dc:"证据描述"`
}

// RefundItemInput 退款商品输入
type RefundItemInput struct {
	OrderItemId uint64  `json:"orderItemId" dc:"订单商品ID" v:"required"`
	ProductId   uint64  `json:"productId" dc:"商品ID" v:"required"`
	SkuId       *uint64 `json:"skuId" dc:"SKU ID"`
	Quantity    int     `json:"quantity" dc:"退款数量" v:"required|gt:0"`
	UnitPrice   float64 `json:"unitPrice" dc:"单价" v:"required|gte:0"`
	TotalPrice  float64 `json:"totalPrice" dc:"小计" v:"required|gte:0"`
	Reason      string  `json:"reason" dc:"退款原因"`
}

// ProcessRefundRequestInput 处理退款申请输入
type ProcessRefundRequestInput struct {
	RefundRequestId uint64              `json:"refundRequestId" dc:"退款申请ID" v:"required"`
	Status          consts.RefundStatus `json:"status" dc:"处理结果" v:"required|in:approved,rejected"`
	ProcessRemark   string              `json:"processRemark" dc:"处理备注"`
}

// GetRefundRequestListInput 获取退款申请列表输入
type GetRefundRequestListInput struct {
	Page    int                 `json:"page" dc:"页码" v:"required|gt:0"`
	Size    int                 `json:"size" dc:"每页数量" v:"required|gt:0|le:100"`
	Status  consts.RefundStatus `json:"status" dc:"状态筛选"`
	StartAt *time.Time          `json:"startAt" dc:"开始时间"`
	EndAt   *time.Time          `json:"endAt" dc:"结束时间"`
}

// RefundRequestOutput 退款申请输出
type RefundRequestOutput struct {
	RefundNo     string              `json:"refundNo" dc:"退款单号"`
	Status       consts.RefundStatus `json:"status" dc:"退款状态"`
	RefundAmount float64             `json:"refundAmount" dc:"退款金额"`
	Message      string              `json:"message" dc:"处理消息"`
}

// RefundRequestItem 退款申请列表项
type RefundRequestItem struct {
	Id           uint64              `json:"id" dc:"退款申请ID"`
	RefundNo     string              `json:"refundNo" dc:"退款单号"`
	OrderId      uint64              `json:"orderId" dc:"订单ID"`
	UserId       uint64              `json:"userId" dc:"用户ID"`
	RefundAmount float64             `json:"refundAmount" dc:"退款金额"`
	RefundReason string              `json:"refundReason" dc:"退款原因"`
	RefundType   consts.RefundType   `json:"refundType" dc:"退款类型"`
	Description  string              `json:"description" dc:"退款描述"`
	Status       consts.RefundStatus `json:"status" dc:"退款状态"`
	RefundMethod consts.RefundMethod `json:"refundMethod" dc:"退款方式"`
	RefundItems  interface{}         `json:"refundItems" dc:"退款商品信息"`
	AppliedAt    *time.Time          `json:"appliedAt" dc:"申请时间"`
	ProcessedAt  *time.Time          `json:"processedAt" dc:"处理时间"`
	CompletedAt  *time.Time          `json:"completedAt" dc:"完成时间"`
	RejectedAt   *time.Time          `json:"rejectedAt" dc:"拒绝时间"`
}

// RefundRequestDetailOutput 退款申请详情输出
type RefundRequestDetailOutput struct {
	Id                  uint64              `json:"id" dc:"退款申请ID"`
	RefundNo            string              `json:"refundNo" dc:"退款单号"`
	OrderId             uint64              `json:"orderId" dc:"订单ID"`
	OrderNo             string              `json:"orderNo" dc:"订单号"`
	UserId              uint64              `json:"userId" dc:"用户ID"`
	PaymentId           uint64              `json:"paymentId" dc:"支付记录ID"`
	PaymentNo           string              `json:"paymentNo" dc:"支付流水号"`
	RefundAmount        float64             `json:"refundAmount" dc:"退款金额"`
	RefundReason        string              `json:"refundReason" dc:"退款原因"`
	RefundType          consts.RefundType   `json:"refundType" dc:"退款类型"`
	Description         string              `json:"description" dc:"退款描述"`
	Status              consts.RefundStatus `json:"status" dc:"退款状态"`
	ProcessorId         *uint64             `json:"processorId" dc:"处理人ID"`
	ProcessRemark       string              `json:"processRemark" dc:"处理备注"`
	RefundMethod        consts.RefundMethod `json:"refundMethod" dc:"退款方式"`
	RefundItems         interface{}         `json:"refundItems" dc:"退款商品信息"`
	RefundAccountInfo   interface{}         `json:"refundAccountInfo" dc:"退款账户信息"`
	EvidenceImages      interface{}         `json:"evidenceImages" dc:"证据图片"`
	EvidenceDescription *string             `json:"evidenceDescription" dc:"证据描述"`
	AppliedAt           *time.Time          `json:"appliedAt" dc:"申请时间"`
	ProcessedAt         *time.Time          `json:"processedAt" dc:"处理时间"`
	CompletedAt         *time.Time          `json:"completedAt" dc:"完成时间"`
	RejectedAt          *time.Time          `json:"rejectedAt" dc:"拒绝时间"`
	Refunds             []*RefundItem       `json:"refunds" dc:"退款记录列表"`
}

// RefundRequestListOutput 退款申请列表输出
type RefundRequestListOutput struct {
	List  []*RefundRequestItem `json:"list" dc:"退款申请列表"`
	Total int                  `json:"total" dc:"总数"`
	Page  int                  `json:"page" dc:"当前页"`
	Size  int                  `json:"size" dc:"每页数量"`
}

// =====================================================
// 退款记录相关模型
// =====================================================

// CreateRefundInput 创建退款记录输入
type CreateRefundInput struct {
	RefundRequestId uint64      `json:"refundRequestId" dc:"退款申请ID" v:"required"`
	RefundDetails   interface{} `json:"refundDetails" dc:"退款详情"`
}

// ProcessThirdPartyRefundInput 处理第三方退款输入
type ProcessThirdPartyRefundInput struct {
	RefundId        uint64                `json:"refundId" dc:"退款记录ID"`
	RefundNo        string                `json:"refundNo" dc:"退款流水号"`
	OriginalTradeNo string                `json:"originalTradeNo" dc:"原交易号"`
	RefundAmount    float64               `json:"refundAmount" dc:"退款金额"`
	Currency        string                `json:"currency" dc:"货币单位"`
	PaymentMethod   uint64                `json:"paymentMethod" dc:"支付方式ID"`
	RefundRequest   *entity.RefundRequest `json:"refundRequest" dc:"退款申请信息"`
}

// RefundOutput 退款记录输出
type RefundOutput struct {
	RefundNo     string                      `json:"refundNo" dc:"退款流水号"`
	Status       consts.RefundDetailedStatus `json:"status" dc:"退款状态"`
	RefundAmount float64                     `json:"refundAmount" dc:"退款金额"`
	Message      string                      `json:"message" dc:"处理消息"`
}

// RefundItem 退款记录项
type RefundItem struct {
	Id                 uint64                      `json:"id" dc:"退款记录ID"`
	RefundNo           string                      `json:"refundNo" dc:"退款流水号"`
	Amount             float64                     `json:"amount" dc:"退款金额"`
	Currency           string                      `json:"currency" dc:"货币单位"`
	Status             consts.RefundDetailedStatus `json:"status" dc:"退款状态"`
	ThirdPartyRefundNo string                      `json:"thirdPartyRefundNo" dc:"第三方退款单号"`
	FailureReason      string                      `json:"failureReason" dc:"失败原因"`
	RefundDetails      interface{}                 `json:"refundDetails" dc:"退款详情"`
	RefundedAt         *time.Time                  `json:"refundedAt" dc:"退款成功时间"`
	FailedAt           *time.Time                  `json:"failedAt" dc:"退款失败时间"`
	CreatedAt          time.Time                   `json:"createdAt" dc:"创建时间"`
}

// RefundStatisticsOutput 退款统计数据输出
type RefundStatisticsOutput struct {
	TotalRequests    int                               `json:"totalRequests"`    // 总退款申请数
	TotalAmount      float64                           `json:"totalAmount"`      // 总退款金额
	StatusStatistics map[string]map[string]interface{} `json:"statusStatistics"` // 状态统计
	TypeStatistics   map[string]map[string]interface{} `json:"typeStatistics"`   // 类型统计
	AverageProcessAt float64                           `json:"averageProcessAt"` // 平均处理时间(小时)
}
