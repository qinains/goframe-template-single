package v1

import (
	"goframe-template-single/internal/consts"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type (
	// CreatePaymentReq 创建支付请求
	CreatePaymentReq struct {
		g.Meta `method:"post" path:"/payment" summary:"创建支付" tags:"支付系统" doc:"创建支付"`

		OrderId       uint64            `json:"orderId" dc:"订单ID" v:"required"`
		UserId        uint64            `json:"userId" dc:"用户ID" v:"required"`
		Amount        float64           `json:"amount" dc:"支付金额" v:"required|min:0.01"`
		Subject       string            `json:"subject" dc:"支付主题" v:"required"`
		Description   string            `json:"description" dc:"支付描述"`
		PaymentMethod string            `json:"paymentMethod" dc:"支付方式" v:"required|in:wechat,alipay,stripe"`
		ReturnURL     string            `json:"returnUrl" dc:"同步返回URL"`
		ClientIP      string            `json:"clientIp" dc:"客户端IP"`
		Extra         map[string]string `json:"extra" dc:"扩展参数"`
	}

	// CreatePaymentRes 创建支付响应
	CreatePaymentRes struct {
		PaymentNo  string               `json:"paymentNo" dc:"支付流水号"`
		PaymentURL string               `json:"paymentUrl" dc:"支付跳转URL"`
		QRCode     string               `json:"qrCode" dc:"二维码内容"`
		Status     consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
		ExpiresAt  int64                `json:"expiresAt" dc:"过期时间戳"`
	}

	// QueryPaymentReq 查询支付请求
	QueryPaymentReq struct {
		g.Meta `method:"get" path:"/payment/{paymentNo}" summary:"查询支付" tags:"支付系统" doc:"查询支付"`

		PaymentNo string `path:"paymentNo" json:"paymentNo" dc:"支付流水号" v:"required"`
	}

	// QueryPaymentRes 查询支付响应
	QueryPaymentRes struct {
		PaymentNo     string               `json:"paymentNo" dc:"支付流水号"`
		OrderNo       string               `json:"orderNo" dc:"订单号"`
		Amount        float64              `json:"amount" dc:"支付金额"`
		Status        consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
		PaidAt        *time.Time           `json:"paidAt" dc:"支付时间"`
		TransactionNo string               `json:"transactionNo" dc:"第三方交易号"`
		PaymentMethod string               `json:"paymentMethod" dc:"支付方式"`
	}

	// ProcessCallbackReq 处理支付回调请求
	ProcessCallbackReq struct {
		g.Meta `method:"post" path:"/payment/callback/{provider}" summary:"处理支付回调" tags:"支付系统" doc:"处理支付回调"`

		Provider  string            `path:"provider" json:"provider" dc:"支付提供商" v:"required|in:wechat,alipay,stripe"`
		Headers   map[string]string `json:"headers" dc:"请求头"`
		Body      string            `json:"body" dc:"请求体"`
		Query     map[string]string `json:"query" dc:"查询参数"`
		Signature string            `json:"signature" dc:"签名"`
		Timestamp int64             `json:"timestamp" dc:"时间戳"`
	}

	// ProcessCallbackRes 处理支付回调响应
	ProcessCallbackRes struct {
		Success       bool                 `json:"success" dc:"是否成功"`
		PaymentNo     string               `json:"paymentNo" dc:"支付流水号"`
		OrderNo       string               `json:"orderNo" dc:"订单号"`
		Amount        float64              `json:"amount" dc:"支付金额"`
		Status        consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
		TransactionNo string               `json:"transactionNo" dc:"第三方交易号"`
		Message       string               `json:"message" dc:"响应消息"`
	}

	// CreateRefundReq 创建退款请求
	CreateRefundReq struct {
		g.Meta `method:"post" path:"/refund" summary:"创建退款" tags:"支付系统" doc:"创建退款"`

		PaymentNo    string            `json:"paymentNo" dc:"原支付流水号" v:"required"`
		OrderNo      string            `json:"orderNo" dc:"订单号" v:"required"`
		RefundAmount float64           `json:"refundAmount" dc:"退款金额" v:"required|min:0.01"`
		RefundReason string            `json:"refundReason" dc:"退款原因" v:"required"`
		Extra        map[string]string `json:"extra" dc:"扩展参数"`
	}

	// CreateRefundRes 创建退款响应
	CreateRefundRes struct {
		RefundNo     string              `json:"refundNo" dc:"退款流水号"`
		OrderNo      string              `json:"orderNo" dc:"订单号"`
		RefundAmount float64             `json:"refundAmount" dc:"退款金额"`
		Status       consts.RefundStatus `json:"status" dc:"退款状态:10=待审核,20=已同意,40=已拒绝,15=处理中,30=已完成,99=已取消"`
		Message      string              `json:"message" dc:"响应消息"`
	}

	// QueryRefundReq 查询退款请求
	QueryRefundReq struct {
		g.Meta `method:"get" path:"/refund/{refundNo}" summary:"查询退款" tags:"支付系统" doc:"查询退款"`

		RefundNo string `path:"refundNo" json:"refundNo" dc:"退款流水号" v:"required"`
	}

	// QueryRefundRes 查询退款响应
	QueryRefundRes struct {
		RefundNo      string              `json:"refundNo" dc:"退款流水号"`
		PaymentNo     string              `json:"paymentNo" dc:"原支付流水号"`
		OrderNo       string              `json:"orderNo" dc:"订单号"`
		RefundAmount  float64             `json:"refundAmount" dc:"退款金额"`
		Status        consts.RefundStatus `json:"status" dc:"退款状态:10=待审核,20=已同意,40=已拒绝,15=处理中,30=已完成,99=已取消"`
		RefundReason  string              `json:"refundReason" dc:"退款原因"`
		RefundAt      *time.Time          `json:"refundAt" dc:"退款时间"`
		TransactionNo string              `json:"transactionNo" dc:"退款交易号"`
	}

	// GetPaymentMethodsReq 获取支付方式请求
	GetPaymentMethodsReq struct {
		g.Meta `method:"get" path:"/payment/methods" summary:"获取支付方式" tags:"支付系统" doc:"获取支付方式"`
	}

	// GetPaymentMethodsRes 获取支付方式响应
	GetPaymentMethodsRes struct {
		Methods []PaymentMethodRes `json:"methods" dc:"支付方式列表"`
	}

	// PaymentMethodRes 支付方式响应
	PaymentMethodRes struct {
		Code string `json:"code" dc:"支付方式代码"`
		Name string `json:"name" dc:"支付方式名称"`
		Icon string `json:"icon" dc:"图标"`
		Desc string `json:"desc" dc:"描述"`
	}

	// CreateWechatJSAPIPaymentReq 创建微信JSAPI支付请求
	CreateWechatJSAPIPaymentReq struct {
		g.Meta `method:"post" path:"/payment/wechat/jsapi" summary:"创建微信JSAPI支付" tags:"微信支付"`

		// 订单信息
		OrderId     uint64 `json:"orderId" dc:"订单ID" v:"required"`
		OutTradeNo  string `json:"outTradeNo" dc:"商户订单号" v:"required"`
		Description string `json:"description" dc:"商品描述" v:"required"`
		TotalAmount int    `json:"totalAmount" dc:"支付金额(分)" v:"required|min:1"`

		// 用户信息
		OpenId string `json:"openId" dc:"用户OpenId" v:"required"`
		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`

		// 其他参数
		Currency string `json:"currency" dc:"货币类型" default:"CNY"`
	}

	// CreateWechatJSAPIPaymentRes 创建微信JSAPI支付响应
	CreateWechatJSAPIPaymentRes struct {
		PaymentNo  string               `json:"paymentNo" dc:"支付流水号"`
		AppID      string               `json:"appId" dc:"应用ID"`
		PrepayId   string               `json:"prepayId" dc:"预支付交易会话标识"`
		Package    string               `json:"package" dc:"扩展字段"`
		SignType   string               `json:"signType" dc:"签名类型"`
		TimeStamp  string               `json:"timeStamp" dc:"时间戳"`
		NonceStr   string               `json:"nonceStr" dc:"随机字符串"`
		PaySign    string               `json:"paySign" dc:"支付签名"`
		QRCode     string               `json:"qrCode" dc:"二维码内容"`
		PaymentURL string               `json:"paymentUrl" dc:"支付链接"`
		Status     consts.PaymentStatus `json:"status" dc:"支付状态:10=待支付,20=处理中,30=已支付,40=已过期,50=部分退款,60=已退款,80=支付成功,99=支付失败/已取消"`
		Message    string               `json:"message" dc:"响应消息"`
	}

	// QueryWechatPaymentReq 查询微信支付请求
	QueryWechatPaymentReq struct {
		g.Meta `method:"get" path:"/payment/wechat/{outTradeNo}" summary:"查询微信支付状态" tags:"微信支付"`

		OutTradeNo string `path:"outTradeNo" json:"outTradeNo" dc:"商户订单号" v:"required"`
		UserId     uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// QueryWechatPaymentRes 查询微信支付响应
	QueryWechatPaymentRes struct {
		OutTradeNo      string     `json:"outTradeNo" dc:"商户订单号"`
		TradeStatus     string     `json:"tradeStatus" dc:"交易状态"`
		TradeStatusDesc string     `json:"tradeStatusDesc" dc:"交易状态描述"`
		TransactionId   string     `json:"transactionId" dc:"微信支付订单号"`
		BankType        string     `json:"bankType" dc:"银行类型"`
		SuccessAt       *time.Time `json:"successAt" dc:"支付完成时间"`
		TotalAmount     int        `json:"totalAmount" dc:"支付金额(分)"`
		Currency        string     `json:"currency" dc:"货币类型"`
		PayerOpenId     string     `json:"payerOpenId" dc:"用户OpenId"`
		CreateAt        *time.Time `json:"createAt" dc:"创建时间"`
		UpdateAt        *time.Time `json:"updateAt" dc:"更新时间"`
		Message         string     `json:"message" dc:"响应消息"`
	}

	// WechatCallbackTestReq 微信支付回调测试请求
	WechatCallbackTestReq struct {
		g.Meta `method:"post" path:"/payment/wechat/callback/test" summary:"处理微信支付回调" tags:"微信支付"`

		// 微信回调参数
		AppId      string `json:"appId" dc:"应用ID"`
		MchId      string `json:"mchId" dc:"商户号"`
		OutTradeNo string `json:"outTradeNo" dc:"商户订单号" v:"required"`
		Signature  string `json:"signature" dc:"签名"`
		Timestamp  int64  `json:"timestamp" dc:"时间戳"`
		Nonce      string `json:"nonce" dc:"随机字符串"`

		// 交易状态参数
		TradeStatus string `json:"tradeStatus" dc:"交易状态值" v:"in:SUCCESS,REFUND,NOTPAY,CLOSED,REVOKED,USERPAYING,PAYERROR"`
		UserId      uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// WechatCallbackTestRes 微信支付回调测试响应
	WechatCallbackTestRes struct {
		Success       bool   `json:"success" dc:"处理成功"`
		OutTradeNo    string `json:"outTradeNo" dc:"商户订单号"`
		TransactionId string `json:"transactionId" dc:"微信支付订单号"`
		TradeStatus   string `json:"tradeStatus" dc:"交易状态"`
		TotalAmount   int    `json:"totalAmount" dc:"支付金额(分)"`
		Message       string `json:"message" dc:"响应消息"`
	}

	// WechatPaymentConfigReq 获取微信支付配置请求
	WechatPaymentConfigReq struct {
		g.Meta `method:"get" path:"/payment/wechat/config" summary:"获取微信支付配置" tags:"微信支付"`
	}

	// WechatPaymentConfigRes 获取微信支付配置响应
	WechatPaymentConfigRes struct {
		Env          string `json:"env" dc:"环境"`
		AppId        string `json:"appId" dc:"应用ID"`
		MchId        string `json:"mchId" dc:"商户号"`
		CertSerialNo string `json:"certSerialNo" dc:"证书序列号"`
		PubKeyId     string `json:"pubKeyId" dc:"公钥ID"`
		NotifyUrl    string `json:"notifyUrl" dc:"回调URL"`
		Message      string `json:"message" dc:"响应消息"`
	}
)
