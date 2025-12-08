package model

import (
	"goframe-template-single/internal/consts"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// PaymentCreateInput 创建支付请求
type PaymentCreateInput struct {
	g.Meta        `doc:"创建支付"`
	OrderId       uint64            `json:"orderId" dc:"订单ID" v:"required"`
	UserId        uint64            `json:"userId" dc:"用户ID" v:"required"`
	PaymentNo     string            `json:"paymentNo" dc:"支付流水号"`
	Amount        float64           `json:"amount" dc:"支付金额" v:"required|min:0.01"`
	Subject       string            `json:"subject" dc:"支付主题" v:"required"`
	Description   string            `json:"description" dc:"支付描述"`
	PaymentMethod string            `json:"paymentMethod" dc:"支付方式" v:"required|in:wechat,alipay,stripe"`
	ReturnURL     string            `json:"returnUrl" dc:"同步返回URL"`
	ClientIP      string            `json:"clientIp" dc:"客户端IP"`
	Extra         map[string]string `json:"extra" dc:"扩展参数"`
}

// PaymentCreateOutput 创建支付响应
type PaymentCreateOutput struct {
	PaymentNo  string               `json:"paymentNo" dc:"支付流水号"`
	PaymentURL string               `json:"paymentUrl" dc:"支付跳转URL"`
	QRCode     string               `json:"qrCode" dc:"二维码内容"`
	Status     consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
	ExpiresAt  int64                `json:"expiresAt" dc:"过期时间戳"`
}

// PaymentQueryInput 查询支付请求
type PaymentQueryInput struct {
	g.Meta    `doc:"查询支付"`
	PaymentNo string `json:"paymentNo" dc:"支付流水号" v:"required"`
}

// PaymentQueryOutput 查询支付响应
type PaymentQueryOutput struct {
	PaymentNo     string               `json:"paymentNo" dc:"支付流水号"`
	OrderNo       string               `json:"orderNo" dc:"订单号"`
	Amount        float64              `json:"amount" dc:"支付金额"`
	Status        consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
	PaidAt        *time.Time           `json:"paidAt" dc:"支付时间"`
	TransactionNo string               `json:"transactionNo" dc:"第三方交易号"`
	PaymentMethod string               `json:"paymentMethod" dc:"支付方式"`
}

// PaymentCallbackInput 支付回调请求
type PaymentCallbackInput struct {
	g.Meta    `doc:"处理支付回调"`
	Provider  string            `json:"provider" dc:"支付提供商"`
	Headers   map[string]string `json:"headers" dc:"请求头"`
	Body      string            `json:"body" dc:"请求体"`
	Query     map[string]string `json:"query" dc:"查询参数"`
	Signature string            `json:"signature" dc:"签名"`
	Timestamp int64             `json:"timestamp" dc:"时间戳"`
}

// PaymentCallbackOutput 支付回调响应
type PaymentCallbackOutput struct {
	Success       bool                 `json:"success" dc:"是否成功"`
	PaymentNo     string               `json:"paymentNo" dc:"支付流水号"`
	OrderNo       string               `json:"orderNo" dc:"订单号"`
	Amount        float64              `json:"amount" dc:"支付金额"`
	Status        consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
	TransactionNo string               `json:"transactionNo" dc:"第三方交易号"`
	Message       string               `json:"message" dc:"响应消息"`
}

// RefundCreateInput 创建退款请求
type RefundCreateInput struct {
	g.Meta       `doc:"创建退款"`
	PaymentNo    string            `json:"paymentNo" dc:"原支付流水号" v:"required"`
	OrderNo      string            `json:"orderNo" dc:"订单号" v:"required"`
	RefundAmount float64           `json:"refundAmount" dc:"退款金额" v:"required|min:0.01"`
	RefundReason string            `json:"refundReason" dc:"退款原因" v:"required"`
	Extra        map[string]string `json:"extra" dc:"扩展参数"`
}

// RefundCreateOutput 创建退款响应
type RefundCreateOutput struct {
	RefundNo     string              `json:"refundNo" dc:"退款流水号"`
	OrderNo      string              `json:"orderNo" dc:"订单号"`
	RefundAmount float64             `json:"refundAmount" dc:"退款金额"`
	Status       consts.RefundStatus `json:"status" dc:"退款状态:10=待审核,20=已同意,40=已拒绝,15=处理中,30=已完成,99=已取消"`
	Message      string              `json:"message" dc:"响应消息"`
}

// RefundQueryInput 查询退款请求
type RefundQueryInput struct {
	g.Meta   `doc:"查询退款"`
	RefundNo string `json:"refundNo" dc:"退款流水号" v:"required"`
}

// RefundQueryOutput 查询退款响应
type RefundQueryOutput struct {
	RefundNo      string              `json:"refundNo" dc:"退款流水号"`
	PaymentNo     string              `json:"paymentNo" dc:"原支付流水号"`
	OrderNo       string              `json:"orderNo" dc:"订单号"`
	RefundAmount  float64             `json:"refundAmount" dc:"退款金额"`
	Status        consts.RefundStatus `json:"status" dc:"退款状态:10=待审核,20=已同意,40=已拒绝,15=处理中,30=已完成,99=已取消"`
	RefundReason  string              `json:"refundReason" dc:"退款原因"`
	RefundAt      *time.Time          `json:"refundAt" dc:"退款时间"`
	TransactionNo string              `json:"transactionNo" dc:"退款交易号"`
}

// PaymentMethod 支付方式
type PaymentMethod struct {
	Code string `json:"code" dc:"支付方式代码"`
	Name string `json:"name" dc:"支付方式名称"`
	Icon string `json:"icon" dc:"图标"`
	Desc string `json:"desc" dc:"描述"`
}

// PaymentMethodsOutput 获取支付方式响应
type PaymentMethodsOutput struct {
	Methods []PaymentMethod `json:"methods" dc:"支付方式列表"`
}

// PaymentRetryInput 重试支付请求
type PaymentRetryInput struct {
	g.Meta    `doc:"重试支付"`
	PaymentNo string `json:"paymentNo" dc:"支付流水号" v:"required"`
}

// PaymentRetryOutput 重试支付响应
type PaymentRetryOutput struct {
	Success    bool                 `json:"success" dc:"是否成功"`
	PaymentNo  string               `json:"paymentNo" dc:"支付流水号"`
	Status     consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
	Message    string               `json:"message" dc:"响应消息"`
	RetryCount int                  `json:"retryCount" dc:"重试次数"`
	MaxRetries int                  `json:"maxRetries" dc:"最大重试次数"`
}

// PaymentStatusInput 支付状态查询请求
type PaymentStatusInput struct {
	g.Meta    `doc:"查询支付状态"`
	PaymentNo string `json:"paymentNo" dc:"支付流水号" v:"required"`
}

// PaymentStatusOutput 支付状态查询响应
type PaymentStatusOutput struct {
	PaymentNo     string               `json:"paymentNo" dc:"支付流水号"`
	OrderNo       string               `json:"orderNo" dc:"订单号"`
	Amount        float64              `json:"amount" dc:"支付金额"`
	Status        consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
	PaymentMethod string               `json:"paymentMethod" dc:"支付方式"`
	TransactionNo string               `json:"transactionNo" dc:"第三方交易号"`
	CreatedAt     time.Time            `json:"createdAt" dc:"创建时间"`
	ExpiresAt     *time.Time           `json:"expiresAt" dc:"过期时间"`
	PaidAt        *time.Time           `json:"paidAt" dc:"支付时间"`
	FailedAt      *time.Time           `json:"failedAt" dc:"失败时间"`
	RetryCount    int                  `json:"retryCount" dc:"重试次数"`
	MaxRetryCount int                  `json:"maxRetryCount" dc:"最大重试次数"`
	FailureReason string               `json:"failureReason" dc:"失败原因"`
}
