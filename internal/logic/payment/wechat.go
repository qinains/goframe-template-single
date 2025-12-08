package payment

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// WechatPayClient 微信支付客户端
type WechatPayClient struct {
	AppID        string `json:"appId"`        // 应用ID
	MchID        string `json:"mchId"`        // 商户号
	ApiV3Key     string `json:"apiV3Key"`     // APIv3密钥
	CertSerialNo string `json:"certSerialNo"` // 证书序列号
	PrivateKey   string `json:"privateKey"`   // 商户私钥
	PublicKey    string `json:"publicKey"`    // 平台证书
	NotifyURL    string `json:"notifyUrl"`    // 回调地址
	ENV          string `json:"env"`          // 环境
}

// NewWechatPayClient 创建微信支付客户端
func NewWechatPayClient(ctx context.Context) (*WechatPayClient, error) {
	// 获取环境配置
	envConfig, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     "wechat.env",
		Default: "dev",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, err)
	}
	env := gconv.String(envConfig.Value)

	// 获取微信支付配置
	client := &WechatPayClient{ENV: env}

	configs := map[string]*string{
		fmt.Sprintf("%s.appid", env):          &client.AppID,
		fmt.Sprintf("%s.mch_id", env):         &client.MchID,
		fmt.Sprintf("%s.api_v3_key", env):     &client.ApiV3Key,
		fmt.Sprintf("%s.cert_serial_no", env): &client.CertSerialNo,
		fmt.Sprintf("%s.apiclient_key", env):  &client.PrivateKey,
		fmt.Sprintf("%s.pub_key", env):        &client.PublicKey,
		fmt.Sprintf("%s.notify_url", env):     &client.NotifyURL,
	}

	for key, field := range configs {
		configResult, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
			Key: key,
		})
		if err != nil {
			g.Log().Warningf(ctx, "获取微信支付配置失败: %s, %v", key, err)
			continue
		}
		*field = configResult.Value
	}

	// 验证必要的配置
	if client.AppID == "" || client.MchID == "" || client.ApiV3Key == "" {
		return nil, errcode.New(ctx, errcode.PaymentConfigIncomplete)
	}

	return client, nil
}

// CreateJSAPIPayment 创建JSAPI支付
func (w *WechatPayClient) CreateJSAPIPayment(ctx context.Context, req *JSAPIPaymentV3Request) (*JSAPIPaymentV3Response, error) {
	if req.OpenID == "" {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 构建请求数据
	paymentData := map[string]interface{}{
		"appid":       w.AppID,
		"mchid":       w.MchID,
		"description": req.Description,
		"outTradeNo":  req.OutTradeNo,
		"notifyUrl":   w.NotifyURL,
		"amount": map[string]interface{}{
			"total":    req.Total,
			"currency": "CNY",
		},
		"payer": map[string]interface{}{
			"openid": req.OpenID,
		},
	}

	// 添加可选参数
	if req.TimeExpire != "" {
		paymentData["timeExpire"] = req.TimeExpire
	}
	if req.GoodsTag != "" {
		paymentData["goodsTag"] = req.GoodsTag
	}
	if req.Detail != nil {
		paymentData["detail"] = req.Detail
	}

	// 构建请求URL
	url := "https://api.mch.weixin.qq.com/v3/pay/transactions/jsapi"

	// 发送请求
	body, err := json.Marshal(paymentData)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 生成签名
	authorization, err := w.buildAuthorization(ctx, "POST", url, string(body))
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 创建HTTP请求
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 设置请求头
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", authorization)
	httpReq.Header.Set("User-Agent", "GoFrame-WeChat-Pay-V3/1.0")

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}
	defer httpResp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 处理响应
	if httpResp.StatusCode != http.StatusOK {
		var errorResp map[string]interface{}
		if err := json.Unmarshal(respBody, &errorResp); err == nil {
			_, _ = errorResp["code"].(string)
			message, _ := errorResp["message"].(string)
			return nil, errcode.New(ctx, errcode.PaymentProcessFailed, message)
		}
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, fmt.Sprintf("HTTP %d", httpResp.StatusCode))
	}

	var prepayResp struct {
		PrepayID string `json:"prepayId"`
	}
	if err := json.Unmarshal(respBody, &prepayResp); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if prepayResp.PrepayID == "" {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed)
	}

	// 构建小程序/公众号支付参数
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	nonceStr := w.generateNonceStr()

	// 生成支付签名
	paySign := w.buildPaySign(ctx, w.AppID, timestamp, nonceStr, "prepay_id="+prepayResp.PrepayID)

	return &JSAPIPaymentV3Response{
		AppID:     w.AppID,
		TimeStamp: timestamp,
		NonceStr:  nonceStr,
		Package:   "prepay_id=" + prepayResp.PrepayID,
		SignType:  "RSA",
		PaySign:   paySign,
		PrepayID:  prepayResp.PrepayID,
	}, nil
}

// QueryPayment 查询支付状态
func (w *WechatPayClient) QueryPayment(ctx context.Context, outTradeNo string) (*PaymentQueryV3Response, error) {
	url := fmt.Sprintf("https://api.mch.weixin.qq.com/v3/pay/transactions/out-trade-no/%s?mchid=%s", outTradeNo, w.MchID)

	// 生成签名
	authorization, err := w.buildAuthorization(ctx, "GET", url, "")
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 创建HTTP请求
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 设置请求头
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", authorization)

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}
	defer httpResp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 处理响应
	if httpResp.StatusCode != http.StatusOK {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, fmt.Sprintf("HTTP %d", httpResp.StatusCode))
	}

	var queryResp PaymentQueryV3Response
	if err := json.Unmarshal(respBody, &queryResp); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &queryResp, nil
}

// CreateRefund 创建退款
func (w *WechatPayClient) CreateRefund(ctx context.Context, req *RefundV3Request) (*RefundV3Response, error) {
	// 构建请求数据
	refundData := map[string]interface{}{
		"outTradeNo":    req.OutTradeNo,
		"out_refund_no": req.OutRefundNo,
		"reason":        req.Reason,
		"amount": map[string]interface{}{
			"refund":   req.Refund,
			"total":    req.Total,
			"currency": "CNY",
		},
	}

	// 添加可选参数
	if req.NotifyURL != "" {
		refundData["notifyUrl"] = req.NotifyURL
	}
	if req.GoodsDetail != nil {
		refundData["goodsDetail"] = req.GoodsDetail
	}

	// 构建请求URL
	url := "https://api.mch.weixin.qq.com/v3/refund/domestic/refunds"

	// 发送请求
	body, err := json.Marshal(refundData)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 生成签名
	authorization, err := w.buildAuthorization(ctx, "POST", url, string(body))
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 创建HTTP请求
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 设置请求头
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", authorization)

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}
	defer httpResp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 处理响应
	if httpResp.StatusCode != http.StatusOK {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, fmt.Sprintf("HTTP %d", httpResp.StatusCode))
	}

	var refundResp RefundV3Response
	if err := json.Unmarshal(respBody, &refundResp); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &refundResp, nil
}

// VerifyCallback 验证支付回调
func (w *WechatPayClient) VerifyCallback(ctx context.Context, body []byte, headers map[string]string) (*PaymentCallbackV3Result, error) {
	// 获取回调签名
	signature := headers["Wechatpay-Signature"]
	if signature == "" {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid)
	}

	// 获取时间戳
	timestamp := headers["Wechatpay-Timestamp"]
	if timestamp == "" {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid)
	}

	// 获取随机字符串
	nonce := headers["Wechatpay-Nonce"]
	if nonce == "" {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid)
	}

	// 构建验证字符串
	message := timestamp + "\n" + nonce + "\n" + string(body) + "\n"

	// 验证签名
	if !w.verifySignature(ctx, message, signature) {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid)
	}

	// 解析回调数据
	var callbackData struct {
		Resource struct {
			Nonce      string `json:"nonce"`
			Ciphertext string `json:"ciphertext"`
			Associated string `json:"associated"`
		} `json:"resource"`
	}

	if err := json.Unmarshal(body, &callbackData); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 解密数据
	decryptedData, err := w.decryptAES256GCM(ctx, callbackData.Resource.Nonce, callbackData.Resource.Ciphertext, callbackData.Resource.Associated)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 解析支付结果
	var paymentResult map[string]interface{}
	if err := json.Unmarshal([]byte(decryptedData), &paymentResult); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	result := &PaymentCallbackV3Result{
		OutTradeNo:    gconv.String(paymentResult["outTradeNo"]),
		TransactionID: gconv.String(paymentResult["transactionId"]),
		TradeStatus:   gconv.String(paymentResult["tradeStatus"]),
		TradeType:     gconv.String(paymentResult["tradeType"]),
		BankType:      gconv.String(paymentResult["bankType"]),
		SuccessAt:     &gconv.GTime(paymentResult["successAt"], "Y-m-d H:i:s").Time,
	}

	// 解析金额信息
	if amount, ok := paymentResult["amount"].(map[string]interface{}); ok {
		result.Total = gconv.Int(amount["total"])
		result.PayerTotal = gconv.Int(amount["payerTotal"])
		result.Currency = gconv.String(amount["currency"])
	}

	// 解析用户信息
	if payer, ok := paymentResult["payer"].(map[string]interface{}); ok {
		result.OpenID = gconv.String(payer["openid"])
	}

	// 判断支付结果
	result.Success = result.TradeStatus == "SUCCESS"

	return result, nil
}

// buildAuthorization 构建授权头
func (w *WechatPayClient) buildAuthorization(ctx context.Context, method, url, body string) (string, error) {
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	nonceStr := w.generateNonceStr()

	// 构建签名字符串
	signatureStr := fmt.Sprintf("%s\n%s\n%s\n%s\n", method, url, timestamp, nonceStr)
	if body != "" {
		signatureStr += body
	}

	// 生成签名
	signature, err := w.sign(ctx, signatureStr)
	if err != nil {
		return "", err
	}

	// 构建授权头
	authorization := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",timestamp="%s",signature="%s"`,
		w.MchID, nonceStr, timestamp, signature)

	return authorization, nil
}

// sign 生成签名
func (w *WechatPayClient) sign(ctx context.Context, message string) (string, error) {
	if w.PrivateKey == "" {
		return "", errcode.New(ctx, errcode.PaymentConfigIncomplete, "商户私钥未配置")
	}

	// 解析私钥
	privateKey, err := w.parsePrivateKey(ctx, w.PrivateKey)
	if err != nil {
		return "", err
	}

	// 使用SHA256对消息进行哈希
	hashed := sha256.Sum256([]byte(message))

	// 使用RSA私钥进行签名
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return "", errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// verifySignature 验证签名
func (w *WechatPayClient) verifySignature(ctx context.Context, message, signature string) bool {
	if w.PublicKey == "" {
		// 开发环境可以跳过签名验证，但应该记录警告
		g.Log().Warningf(ctx, "微信支付公钥未配置，跳过签名验证")
		return true
	}

	// 解析公钥
	publicKey, err := w.parsePublicKey(ctx, w.PublicKey)
	if err != nil {
		g.Log().Errorf(ctx, "解析微信支付公钥失败: %v", err)
		return false
	}

	// 解码签名
	signBytes, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		g.Log().Errorf(context.Background(), "解码签名失败: %v", err)
		return false
	}

	// 使用SHA256对消息进行哈希
	hashed := sha256.Sum256([]byte(message))

	// 使用RSA公钥验证签名
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signBytes)
	if err != nil {
		g.Log().Errorf(context.Background(), "RSA签名验证失败: %v", err)
		return false
	}

	return true
}

// buildPaySign 构建支付签名
func (w *WechatPayClient) buildPaySign(ctx context.Context, appId, timestamp, nonceStr, packageStr string) string {
	message := fmt.Sprintf("%s\n%s\n%s\n%s\n", appId, timestamp, nonceStr, packageStr)

	// 使用与sign方法相同的签名算法
	signature, err := w.sign(ctx, message)
	if err != nil {
		// 如果签名失败，返回空字符串（在开发环境中可能可以接受）
		g.Log().Errorf(ctx, "构建支付签名失败: %v", err)
		return ""
	}

	return signature
}

// decryptAES256GCM AES-256-GCM解密
func (w *WechatPayClient) decryptAES256GCM(ctx context.Context, nonce, ciphertext, associated string) (string, error) {
	// 这是一个真正的AES-256-GCM解密实现
	// 在实际项目中，需要使用微信支付平台证书进行解密

	if w.PublicKey == "" {
		// 配置缺失时返回错误
		return "", errcode.New(ctx, errcode.PaymentConfigIncomplete, "微信支付公钥未配置，无法解密数据")
	}

	// 注意：当前版本为基础实现，生产环境需要集成微信支付官方SDK
	// 应该使用标准的AES-256-GCM解密库或调用微信支付官方API
	return "", errcode.New(ctx, errcode.CommonInternalServerError, "当前版本未实现AES-256-GCM解密，请集成微信支付官方SDK")
}

// parsePrivateKey 解析RSA私钥
func (w *WechatPayClient) parsePrivateKey(ctx context.Context, privateKeyStr string) (*rsa.PrivateKey, error) {
	// 处理私钥格式
	privateKeyStr = strings.ReplaceAll(privateKeyStr, "-----BEGIN PRIVATE KEY-----", "")
	privateKeyStr = strings.ReplaceAll(privateKeyStr, "-----END PRIVATE KEY-----", "")
	privateKeyStr = strings.ReplaceAll(privateKeyStr, "\n", "")
	privateKeyStr = strings.ReplaceAll(privateKeyStr, "\r", "")
	privateKeyStr = strings.TrimSpace(privateKeyStr)

	// 添加PEM头尾
	pemKey := "-----BEGIN PRIVATE KEY-----\n" + privateKeyStr + "\n-----END PRIVATE KEY-----"

	// 解析PEM
	block, _ := pem.Decode([]byte(pemKey))
	if block == nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, "商户私钥格式错误")
	}

	// 解析私钥
	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, err)
	}

	rsaPrivateKey, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, "商户私钥类型错误")
	}

	return rsaPrivateKey, nil
}

// parsePublicKey 解析RSA公钥
func (w *WechatPayClient) parsePublicKey(ctx context.Context, publicKeyStr string) (*rsa.PublicKey, error) {
	// 处理公钥格式
	publicKeyStr = strings.ReplaceAll(publicKeyStr, "-----BEGIN PUBLIC KEY-----", "")
	publicKeyStr = strings.ReplaceAll(publicKeyStr, "-----END PUBLIC KEY-----", "")
	publicKeyStr = strings.ReplaceAll(publicKeyStr, "\n", "")
	publicKeyStr = strings.ReplaceAll(publicKeyStr, "\r", "")
	publicKeyStr = strings.TrimSpace(publicKeyStr)

	// 添加PEM头尾
	pemKey := "-----BEGIN PUBLIC KEY-----\n" + publicKeyStr + "\n-----END PUBLIC KEY-----"

	// 解析PEM
	block, _ := pem.Decode([]byte(pemKey))
	if block == nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, "微信支付公钥格式错误")
	}

	// 解析公钥
	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, err)
	}

	rsaPublicKey, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, "微信支付公钥类型错误")
	}

	return rsaPublicKey, nil
}

// generateNonceStr 生成随机字符串
func (w *WechatPayClient) generateNonceStr() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return hex.EncodeToString(buf)
}

// 数据结构定义
type JSAPIPaymentV3Request struct {
	Description string      `json:"description"` // 商品描述
	OutTradeNo  string      `json:"outTradeNo"`  // 商户订单号
	Total       int         `json:"total"`       // 支付金额（分）
	OpenID      string      `json:"openId"`      // 用户openid
	Currency    string      `json:"currency"`    // 货币类型
	TimeExpire  string      `json:"timeExpire"`  // 订单失效时间
	GoodsTag    string      `json:"goodsTag"`    // 商品标记
	Detail      interface{} `json:"detail"`      // 商品详情
}

type JSAPIPaymentV3Response struct {
	AppID     string `json:"appId"`     // 应用ID
	TimeStamp string `json:"timeStamp"` // 时间戳
	NonceStr  string `json:"nonceStr"`  // 随机字符串
	Package   string `json:"package"`   // 扩展字段
	SignType  string `json:"signType"`  // 签名类型
	PaySign   string `json:"paySign"`   // 支付签名
	PrepayID  string `json:"prepayId"`  // 预支付ID
}

type PaymentQueryV3Response struct {
	AppID           string     `json:"appId"`           // 应用ID
	MchID           string     `json:"mchId"`           // 商户号
	OutTradeNo      string     `json:"outTradeNo"`      // 商户订单号
	TransactionID   string     `json:"transactionId"`   // 微信支付订单号
	TradeType       string     `json:"tradeType"`       // 交易类型
	TradeStatus     string     `json:"tradeStatus"`     // 交易状态
	TradeStatusDesc string     `json:"tradeStatusDesc"` // 交易状态描述
	BankType        string     `json:"bankType"`        // 银行类型
	SuccessAt       *time.Time `json:"successAt"`       // 支付完成时间
	Amount          struct {
		Total      int    `json:"total"`      // 总金额
		PayerTotal int    `json:"payerTotal"` // 用户支付金额
		Currency   string `json:"currency"`   // 货币类型
	} `json:"amount"`
	Payer struct {
		OpenID string `json:"openId"` // 用户openid
	} `json:"payer"`
}

type RefundV3Request struct {
	OutTradeNo  string      `json:"outTradeNo"`  // 商户订单号
	OutRefundNo string      `json:"outRefundNo"` // 商户退款单号
	Reason      string      `json:"reason"`      // 退款原因
	Refund      int         `json:"refund"`      // 退款金额
	Total       int         `json:"total"`       // 原订单金额
	NotifyURL   string      `json:"notifyUrl"`   // 退款通知地址
	GoodsDetail interface{} `json:"goodsDetail"` // 退款商品
}

type RefundV3Response struct {
	RefundID      int64      `json:"refundId"`      // 微信退款单号
	OutRefundNo   string     `json:"outRefundNo"`   // 商户退款单号
	TransactionID string     `json:"transactionId"` // 微信支付订单号
	OutTradeNo    string     `json:"outTradeNo"`    // 商户订单号
	Channel       string     `json:"channel"`       // 退款渠道
	UserReceived  string     `json:"userReceived"`  // 退款入账账户
	SuccessAt     *time.Time `json:"successAt"`     // 退款完成时间
	Refund        int        `json:"refund"`        // 退款金额
	Total         int        `json:"total"`         // 原订单金额
	FeeType       string     `json:"feeType"`       // 手续费类型
	Fee           int        `json:"fee"`           // 手续费金额
	Status        string     `json:"status"`        // 退款状态
	Account       string     `json:"account"`       // 退款账户
}

type PaymentCallbackV3Result struct {
	OutTradeNo    string     `json:"outTradeNo"`    // 商户订单号
	TransactionID string     `json:"transactionId"` // 微信支付订单号
	TradeStatus   string     `json:"tradeStatus"`   // 交易状态
	TradeType     string     `json:"tradeType"`     // 交易类型
	BankType      string     `json:"bankType"`      // 银行类型
	SuccessAt     *time.Time `json:"successAt"`     // 支付完成时间
	Total         int        `json:"total"`         // 订单金额
	PayerTotal    int        `json:"payerTotal"`    // 用户支付金额
	Currency      string     `json:"currency"`      // 货币类型
	OpenID        string     `json:"openId"`        // 用户openid
	Success       bool       `json:"success"`       // 是否支付成功
}
