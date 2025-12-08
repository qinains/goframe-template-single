//nolint:tagliatelle
package payment

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// AlipayClient 支付宝支付客户端
type AlipayClient struct {
	AppID           string `json:"appId"`           // 应用ID
	PrivateKey      string `json:"privateKey"`      // 应用私钥
	AlipayPublicKey string `json:"alipayPublicKey"` // 支付宝公钥
	GatewayURL      string `json:"gatewayUrl"`      // 支付宝网关地址
	NotifyURL       string `json:"notifyUrl"`       // 异步通知地址
	ReturnURL       string `json:"returnUrl"`       // 同步跳转地址
	ENV             string `json:"env"`             // 环境
}

// NewAlipayClient 创建支付宝支付客户端
func NewAlipayClient(ctx context.Context) (*AlipayClient, error) {
	// 获取环境配置
	envConfig, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     "alipay.env",
		Default: "dev",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, err)
	}
	env := gconv.String(envConfig.Value)

	// 获取支付宝配置
	client := &AlipayClient{ENV: env}

	configs := map[string]*string{
		fmt.Sprintf("%s.appid", env):             &client.AppID,
		fmt.Sprintf("%s.private_key", env):       &client.PrivateKey,
		fmt.Sprintf("%s.alipay_public_key", env): &client.AlipayPublicKey,
		fmt.Sprintf("%s.gateway_url", env):       &client.GatewayURL,
		fmt.Sprintf("%s.notify_url", env):        &client.NotifyURL,
		fmt.Sprintf("%s.return_url", env):        &client.ReturnURL,
	}

	for key, field := range configs {
		configResult, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
			Key: key,
		})
		if err != nil {
			g.Log().Warningf(ctx, "获取支付宝配置失败: %s, %v", key, err)
			continue
		}
		*field = configResult.Value
	}

	// 设置默认网关地址
	if client.GatewayURL == "" {
		if env == "prod" {
			client.GatewayURL = "https://openapi.alipay.com/gateway.do"
		} else {
			client.GatewayURL = "https://openapi.alipaydev.com/gateway.do"
		}
	}

	// 验证必要的配置
	if client.AppID == "" || client.PrivateKey == "" || client.AlipayPublicKey == "" {
		return nil, errcode.New(ctx, errcode.PaymentConfigIncomplete)
	}

	return client, nil
}

// CreatePagePayment 创建网页支付
func (a *AlipayClient) CreatePagePayment(ctx context.Context, req *PagePaymentRequest) (*PagePaymentResponse, error) {
	if req.OutTradeNo == "" || req.TotalAmount <= 0 {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 构建公共参数
	commonParams := map[string]string{
		"app_id":    a.AppID,
		"method":    "alipay.trade.page.pay",
		"format":    "JSON",
		"charset":   "UTF-8",
		"signType":  "RSA2",
		"timestamp": fmt.Sprintf("%d", time.Now().Unix()),
		"version":   "1.0",
		"notifyUrl": a.NotifyURL,
		"returnUrl": a.ReturnURL,
	}

	// 构建业务参数
	bizParams := map[string]interface{}{
		"outTradeNo":  req.OutTradeNo,
		"productCode": "FAST_INSTANT_TRADE_PAY",
		"totalAmount": fmt.Sprintf("%.2f", req.TotalAmount),
		"subject":     req.Subject,
	}

	if req.Body != "" {
		bizParams["body"] = req.Body
	}

	// 序列化业务参数
	bizContent, err := json.Marshal(bizParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	commonParams["biz_content"] = string(bizContent)

	// 生成签名
	signature, err := a.generateSign(ctx, commonParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	commonParams["sign"] = signature

	// 构建支付URL
	paymentURL := a.GatewayURL + "?" + a.buildQuery(commonParams)

	return &PagePaymentResponse{
		PaymentURL: paymentURL,
		OutTradeNo: req.OutTradeNo,
	}, nil
}

// CreateJSAPIPayment 创建JSAPI支付
func (a *AlipayClient) CreateJSAPIPayment(ctx context.Context, req *AlipayJSAPIPaymentRequest) (*AlipayJSAPIPaymentResponse, error) {
	if req.OutTradeNo == "" || req.TotalAmount <= 0 || req.BuyerID == "" {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 构建公共参数
	commonParams := map[string]string{
		"app_id":    a.AppID,
		"method":    "alipay.trade.create",
		"format":    "JSON",
		"charset":   "UTF-8",
		"signType":  "RSA2",
		"timestamp": fmt.Sprintf("%d", time.Now().Unix()),
		"version":   "1.0",
		"notifyUrl": a.NotifyURL,
	}

	// 构建业务参数
	bizParams := map[string]interface{}{
		"outTradeNo":  req.OutTradeNo,
		"totalAmount": fmt.Sprintf("%.2f", req.TotalAmount),
		"subject":     req.Subject,
		"buyerId":     req.BuyerID,
		"productCode": "JSAPI_PAY",
	}

	if req.Body != "" {
		bizParams["body"] = req.Body
	}

	// 序列化业务参数
	bizContent, err := json.Marshal(bizParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	commonParams["biz_content"] = string(bizContent)

	// 生成签名
	signature, err := a.generateSign(ctx, commonParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	commonParams["sign"] = signature

	// 发送请求创建交易
	alipayResponse, err := a.sendRequest(ctx, commonParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 解析响应
	var response struct {
		AlipayTradeCreateResponse struct {
			Code        string `json:"code"`
			Msg         string `json:"msg"`
			TradeNo     string `json:"tradeNo"`
			OutTradeNo  string `json:"outTradeNo"`
			TotalAmount string `json:"totalAmount"`
			PayURL      string `json:"payUrl"`
		} `json:"alipay_trade_create_response"`
	}

	if err := json.Unmarshal([]byte(alipayResponse), &response); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if response.AlipayTradeCreateResponse.Code != "10000" {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, response.AlipayTradeCreateResponse.Msg)
	}

	return &AlipayJSAPIPaymentResponse{
		TradeNo:     response.AlipayTradeCreateResponse.TradeNo,
		OutTradeNo:  response.AlipayTradeCreateResponse.OutTradeNo,
		PayURL:      response.AlipayTradeCreateResponse.PayURL,
		TotalAmount: response.AlipayTradeCreateResponse.TotalAmount,
	}, nil
}

// QueryPayment 查询支付状态
func (a *AlipayClient) QueryPayment(ctx context.Context, outTradeNo string) (*AlipayPaymentQueryResponse, error) {
	if outTradeNo == "" {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 构建公共参数
	commonParams := map[string]string{
		"app_id":    a.AppID,
		"method":    "alipay.trade.query",
		"format":    "JSON",
		"charset":   "UTF-8",
		"signType":  "RSA2",
		"timestamp": fmt.Sprintf("%d", time.Now().Unix()),
		"version":   "1.0",
	}

	// 构建业务参数
	bizParams := map[string]interface{}{
		"outTradeNo": outTradeNo,
	}

	// 序列化业务参数
	bizContent, err := json.Marshal(bizParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	commonParams["biz_content"] = string(bizContent)

	// 生成签名
	signature, err := a.generateSign(ctx, commonParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	commonParams["sign"] = signature

	// 发送请求
	alipayResponse, err := a.sendRequest(ctx, commonParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, err)
	}

	// 解析响应
	var response struct {
		AlipayTradeQueryResponse struct {
			Code           string `json:"code"`
			Msg            string `json:"msg"`
			TradeNo        string `json:"tradeNo"`
			OutTradeNo     string `json:"outTradeNo"`
			TradeStatus    string `json:"tradeStatus"`
			TotalAmount    string `json:"totalAmount"`
			BuyerPayAmount string `json:"buyer_pay_amount"`
			InvoiceAmount  string `json:"invoiceAmount"`
			PointAmount    string `json:"pointAmount"`
			RefundFee      string `json:"refundFee"`
			SendPayDate    string `json:"send_pay_date"`
			Currency       string `json:"currency"`
			Charset        string `json:"charset"`
			BuyerID        string `json:"buyerId"`
			BuyerLogonID   string `json:"buyer_logon_id"`
			BuyerUserType  string `json:"buyer_user_type"`
			GmtCreate      string `json:"gmtCreate"`
			GmtPayment     string `json:"gmtPayment"`
			GmtRefund      string `json:"gmtRefund"`
			GmtClose       string `json:"gmtClose"`
			FundBillList   string `json:"fund_bill_list"`
			ReturnInfo     string `json:"returnInfo"`
			Subject        string `json:"subject"`
			Body           string `json:"body"`
			ExtraParam     string `json:"extraParam"`
			PassbackParams string `json:"passbackParams"`
		} `json:"alipay_trade_query_response"`
	}

	if err := json.Unmarshal([]byte(alipayResponse), &response); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if response.AlipayTradeQueryResponse.Code != "10000" {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, response.AlipayTradeQueryResponse.Msg)
	}

	return &AlipayPaymentQueryResponse{
		TradeNo:        response.AlipayTradeQueryResponse.TradeNo,
		OutTradeNo:     response.AlipayTradeQueryResponse.OutTradeNo,
		TradeStatus:    response.AlipayTradeQueryResponse.TradeStatus,
		TotalAmount:    response.AlipayTradeQueryResponse.TotalAmount,
		BuyerPayAmount: response.AlipayTradeQueryResponse.BuyerPayAmount,
		Currency:       response.AlipayTradeQueryResponse.Currency,
		BuyerID:        response.AlipayTradeQueryResponse.BuyerID,
		Subject:        response.AlipayTradeQueryResponse.Subject,
		Body:           response.AlipayTradeQueryResponse.Body,
		GmtCreate:      response.AlipayTradeQueryResponse.GmtCreate,
		GmtPayment:     response.AlipayTradeQueryResponse.GmtPayment,
		GmtRefund:      response.AlipayTradeQueryResponse.GmtRefund,
		GmtClose:       response.AlipayTradeQueryResponse.GmtClose,
		Success:        response.AlipayTradeQueryResponse.TradeStatus == "TRADE_SUCCESS",
	}, nil
}

// CreateRefund 创建退款
func (a *AlipayClient) CreateRefund(ctx context.Context, req *AlipayRefundRequest) (*AlipayRefundResponse, error) {
	if req.OutTradeNo == "" || req.RefundAmount <= 0 {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 构建公共参数
	commonParams := map[string]string{
		"app_id":    a.AppID,
		"method":    "alipay.trade.refund",
		"format":    "JSON",
		"charset":   "UTF-8",
		"signType":  "RSA2",
		"timestamp": fmt.Sprintf("%d", time.Now().Unix()),
		"version":   "1.0",
	}

	// 构建业务参数
	bizParams := map[string]interface{}{
		"outTradeNo":   req.OutTradeNo,
		"refundAmount": fmt.Sprintf("%.2f", req.RefundAmount),
		"refundReason": req.RefundReason,
	}

	if req.OutRequestNo != "" {
		bizParams["out_request_no"] = req.OutRequestNo
	}

	// 序列化业务参数
	bizContent, err := json.Marshal(bizParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	commonParams["biz_content"] = string(bizContent)

	// 生成签名
	signature, err := a.generateSign(ctx, commonParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	commonParams["sign"] = signature

	// 发送请求
	alipayResponse, err := a.sendRequest(ctx, commonParams)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}

	// 解析响应
	var response struct {
		AlipayTradeRefundResponse struct {
			Code             string     `json:"code"`
			Msg              string     `json:"msg"`
			TradeNo          string     `json:"tradeNo"`
			OutTradeNo       string     `json:"outTradeNo"`
			BuyerID          string     `json:"buyerId"`
			FundChange       string     `json:"fundChange"`
			OutRequestNo     string     `json:"out_request_no"`
			RefundAmount     string     `json:"refundAmount"`
			RefundFee        string     `json:"refundFee"`
			RefundAt         *time.Time `json:"gmtRefundPayAt"`
			RefundDetailList string     `json:"refund_detail_item_list"`
		} `json:"alipay_trade_refund_response"`
	}

	if err := json.Unmarshal([]byte(alipayResponse), &response); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	if response.AlipayTradeRefundResponse.Code != "10000" {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, response.AlipayTradeRefundResponse.Msg)
	}

	return &AlipayRefundResponse{
		TradeNo:      response.AlipayTradeRefundResponse.TradeNo,
		OutTradeNo:   response.AlipayTradeRefundResponse.OutTradeNo,
		OutRequestNo: response.AlipayTradeRefundResponse.OutRequestNo,
		RefundAmount: response.AlipayTradeRefundResponse.RefundAmount,
		RefundFee:    response.AlipayTradeRefundResponse.RefundFee,
		RefundAt:     response.AlipayTradeRefundResponse.RefundAt,
		FundChange:   response.AlipayTradeRefundResponse.FundChange,
		Success:      response.AlipayTradeRefundResponse.FundChange == "Y",
	}, nil
}

// VerifyCallback 验证支付回调
func (a *AlipayClient) VerifyCallback(ctx context.Context, params map[string]string) (*CallbackResult, error) {
	// 获取签名
	sign := params["sign"]
	if sign == "" {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid)
	}

	// 获取签名类型
	signType := params["signType"]
	if signType != "RSA2" {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid)
	}

	// 移除sign和sign_type参数用于验证
	verifyParams := make(map[string]string)
	for k, v := range params {
		if k != "sign" && k != "signType" {
			verifyParams[k] = v
		}
	}

	// 生成待签名字符串
	signContent := a.buildSignContent(verifyParams)

	// 验证签名
	if !a.verifySign(ctx, signContent, sign) {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid)
	}

	// 解析回调结果
	result := &CallbackResult{
		OutTradeNo:  params["outTradeNo"],
		TradeNo:     params["tradeNo"],
		TotalAmount: params["totalAmount"],
		BuyerID:     params["buyerId"],
		Subject:     params["subject"],
		Body:        params["body"],
		GmtPayment:  params["gmtPayment"],
	}

	// 判断支付状态
	if params["tradeStatus"] == "TRADE_SUCCESS" {
		result.Success = true
		result.TradeStatus = params["tradeStatus"]
	} else {
		result.Success = false
		result.TradeStatus = params["tradeStatus"]
		result.Error = params["tradeStatus"]
	}

	return result, nil
}

// sendRequest 发送请求到支付宝
func (a *AlipayClient) sendRequest(ctx context.Context, params map[string]string) (string, error) {
	// 构建请求URL
	requestURL := a.buildQuery(params)

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.GatewayURL, strings.NewReader(""))
	if err != nil {
		return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 设置查询参数
	req.URL.RawQuery = requestURL

	// 设置请求头
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return string(body), nil
}

// generateSign 生成签名
func (a *AlipayClient) generateSign(ctx context.Context, params map[string]string) (string, error) {
	// 构建待签名字符串
	signContent := a.buildSignContent(params)

	// 解析私钥
	privateKey, err := a.parsePrivateKey(ctx, a.PrivateKey)
	if err != nil {
		return "", err
	}

	// 生成RSA签名
	hashed := sha256.Sum256([]byte(signContent))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// verifySign 验证签名
func (a *AlipayClient) verifySign(ctx context.Context, signContent, signature string) bool {
	// 解析支付宝公钥
	publicKey, err := a.parsePublicKey(ctx, a.AlipayPublicKey)
	if err != nil {
		g.Log().Warningf(ctx, "解析支付宝公钥失败: %v", err)
		return false
	}

	// 解码签名
	signBytes, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		g.Log().Warningf(ctx, "解码签名失败: %v", err)
		return false
	}

	// 生成哈希
	hashed := sha256.Sum256([]byte(signContent))

	// 验证签名
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signBytes)
	return err == nil
}

// buildSignContent 构建待签名字符串
func (a *AlipayClient) buildSignContent(params map[string]string) string {
	// 按键名排序
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 构建待签名字符串
	var signParts []string
	for _, key := range keys {
		value := params[key]
		if value != "" {
			signParts = append(signParts, fmt.Sprintf("%s=%s", key, value))
		}
	}

	return strings.Join(signParts, "&")
}

// buildQuery 构建查询字符串
func (a *AlipayClient) buildQuery(params map[string]string) string {
	// 按键名排序
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 构建查询字符串
	var queryParts []string
	for _, key := range keys {
		value := url.QueryEscape(params[key])
		queryParts = append(queryParts, fmt.Sprintf("%s=%s", key, value))
	}

	return strings.Join(queryParts, "&")
}

// parsePrivateKey 解析私钥
func (a *AlipayClient) parsePrivateKey(ctx context.Context, privateKeyStr string) (*rsa.PrivateKey, error) {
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
		return nil, errcode.New(ctx, errcode.PaymentConfigError, "私钥格式错误")
	}

	// 解析私钥
	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, err)
	}

	rsaPrivateKey, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, "私钥类型错误")
	}

	return rsaPrivateKey, nil
}

// parsePublicKey 解析公钥
func (a *AlipayClient) parsePublicKey(ctx context.Context, publicKeyStr string) (*rsa.PublicKey, error) {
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
		return nil, errcode.New(ctx, errcode.PaymentConfigError, "公钥格式错误")
	}

	// 解析公钥
	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, err)
	}

	rsaPublicKey, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, "公钥类型错误")
	}

	return rsaPublicKey, nil
}

// 数据结构定义

type PagePaymentRequest struct {
	OutTradeNo  string  `json:"outTradeNo"`  // 商户订单号
	TotalAmount float64 `json:"totalAmount"` // 支付金额
	Subject     string  `json:"subject"`     // 订单标题
	Body        string  `json:"body"`        // 订单描述
}

type PagePaymentResponse struct {
	PaymentURL string `json:"paymentUrl"` // 支付URL
	OutTradeNo string `json:"outTradeNo"` // 商户订单号
}

type AlipayJSAPIPaymentRequest struct {
	OutTradeNo  string  `json:"outTradeNo"`  // 商户订单号
	TotalAmount float64 `json:"totalAmount"` // 支付金额
	Subject     string  `json:"subject"`     // 订单标题
	Body        string  `json:"body"`        // 订单描述
	BuyerID     string  `json:"buyerId"`     // 买家ID
}

type AlipayJSAPIPaymentResponse struct {
	TradeNo     string `json:"tradeNo"`     // 支付宝交易号
	OutTradeNo  string `json:"outTradeNo"`  // 商户订单号
	PayURL      string `json:"payUrl"`      // 支付跳转链接
	TotalAmount string `json:"totalAmount"` // 支付金额
}

type AlipayPaymentQueryResponse struct {
	TradeNo        string `json:"tradeNo"`        // 支付宝交易号
	OutTradeNo     string `json:"outTradeNo"`     // 商户订单号
	TradeStatus    string `json:"tradeStatus"`    // 交易状态
	TotalAmount    string `json:"totalAmount"`    // 订单金额
	BuyerPayAmount string `json:"buyerPayAmount"` // 用户支付金额
	Currency       string `json:"currency"`       // 币种代码
	BuyerID        string `json:"buyerId"`        // 买家ID
	Subject        string `json:"subject"`        // 订单标题
	Body           string `json:"body"`           // 订单描述
	GmtCreate      string `json:"gmtCreate"`      // 交易创建时间
	GmtPayment     string `json:"gmtPayment"`     // 交易支付时间
	GmtRefund      string `json:"gmtRefund"`      // 交易退款时间
	GmtClose       string `json:"gmtClose"`       // 交易关闭时间
	Success        bool   `json:"success"`        // 是否成功
}

type AlipayRefundRequest struct {
	OutTradeNo   string  `json:"outTradeNo"`   // 商户订单号
	OutRequestNo string  `json:"outRequestNo"` // 退款请求号
	RefundAmount float64 `json:"refundAmount"` // 退款金额
	RefundReason string  `json:"refundReason"` // 退款原因
}

type AlipayRefundResponse struct {
	TradeNo      string     `json:"tradeNo"`      // 支付宝交易号
	OutTradeNo   string     `json:"outTradeNo"`   // 商户订单号
	OutRequestNo string     `json:"outRequestNo"` // 退款请求号
	RefundAmount string     `json:"refundAmount"` // 退款金额
	RefundFee    string     `json:"refundFee"`    // 退款手续费
	RefundAt     *time.Time `json:"refundAt"`     // 退款时间
	FundChange   string     `json:"fundChange"`   // 资金变动
	Success      bool       `json:"success"`      // 是否成功
}

type CallbackResult struct {
	OutTradeNo  string `json:"outTradeNo"`  // 商户订单号
	TradeNo     string `json:"tradeNo"`     // 支付宝交易号
	TotalAmount string `json:"totalAmount"` // 支付金额
	BuyerID     string `json:"buyerId"`     // 买家ID
	Subject     string `json:"subject"`     // 订单标题
	Body        string `json:"body"`        // 订单描述
	GmtPayment  string `json:"gmtPayment"`  // 支付时间
	TradeStatus string `json:"tradeStatus"` // 交易状态
	Success     bool   `json:"success"`     // 是否成功
	Error       string `json:"error"`       // 错误信息
}
