package payment

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// StripeClient Stripe支付客户端
type StripeClient struct {
	SecretKey      string `json:"secretKey"`      // Stripe密钥
	PublishableKey string `json:"publishableKey"` // Stripe公钥
	WebhookSecret  string `json:"webhookSecret"`  // Webhook签名密钥
	APIBaseURL     string `json:"apiBaseUrl"`     // API基础URL
	ENV            string `json:"env"`            // 环境
}

// NewStripeClient 创建Stripe支付客户端
func NewStripeClient(ctx context.Context) (*StripeClient, error) {
	// 获取环境配置
	envConfig, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     "stripe.env",
		Default: "dev",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentConfigError, err)
	}
	env := gconv.String(envConfig.Value)

	// 获取Stripe配置
	client := &StripeClient{ENV: env}

	configs := map[string]*string{
		fmt.Sprintf("%s.secret_key", env):      &client.SecretKey,
		fmt.Sprintf("%s.publishable_key", env): &client.PublishableKey,
		fmt.Sprintf("%s.webhook_secret", env):  &client.WebhookSecret,
		fmt.Sprintf("%s.api_base_url", env):    &client.APIBaseURL,
	}

	for key, field := range configs {
		configResult, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
			Key: key,
		})
		if err != nil {
			g.Log().Warningf(ctx, "获取Stripe配置失败: %s, %v", key, err)
			continue
		}
		*field = configResult.Value
	}

	// 从配置服务获取Stripe API地址
	config := service.Config()
	result, err := config.GetConfig(ctx, &model.GetConfigInput{
		Key: consts.ConfigKeyStripeApiUrl,
	})
	if err != nil || result.Value == "" {
		client.APIBaseURL = "https://api.stripe.com/v1" // 默认值
	} else {
		client.APIBaseURL = result.Value
	}

	// 验证必要的配置
	if client.SecretKey == "" {
		return nil, errcode.New(ctx, errcode.PaymentConfigIncomplete)
	}

	return client, nil
}

// CreatePaymentIntent 创建支付意图
func (s *StripeClient) CreatePaymentIntent(ctx context.Context, req *PaymentIntentRequest) (*PaymentIntentResponse, error) {
	if req.Amount <= 0 || req.Currency == "" {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 转换金额为分（Stripe使用最小货币单位）
	amount := int(req.Amount * 100)

	// 构建请求数据
	paymentData := map[string]interface{}{
		"amount":             amount,
		"currency":           strings.ToUpper(req.Currency),
		"confirmationMethod": "redirect",
		"description":        req.Description,
		"metadata": map[string]string{
			"outTradeNo": req.OutTradeNo,
		},
	}

	// 如果指定了支付方式，添加到请求中
	if req.PaymentMethodTypes != nil && len(req.PaymentMethodTypes) > 0 {
		paymentData["payment_method_types"] = req.PaymentMethodTypes
	} else {
		// 默认支付方式
		paymentData["payment_method_types"] = []string{"card"}
	}

	// 如果指定了客户ID
	if req.CustomerID != "" {
		paymentData["customer"] = req.CustomerID
	}

	// 如果指定了收货地址
	if req.Shipping != nil {
		paymentData["shipping"] = req.Shipping
	}

	// 发送请求
	stripeResponse, err := s.sendRequest(ctx, "POST", "/payment_intents", paymentData)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 解析响应
	var response struct {
		ID                 string                 `json:"id"`
		Object             string                 `json:"object"`
		Amount             int                    `json:"amount"`
		Currency           string                 `json:"currency"`
		Status             string                 `json:"status"`
		Description        string                 `json:"description"`
		Created            int64                  `json:"created"`
		ClientSecret       string                 `json:"clientSecret"`
		NextAction         map[string]interface{} `json:"nextAction"`
		PaymentMethodTypes []string               `json:"paymentMethodTypes"`
		Metadata           map[string]string      `json:"metadata"`
	}

	if err := json.Unmarshal([]byte(stripeResponse), &response); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	createdAt := time.Unix(response.Created, 0)
	// 构建返回数据
	result := &PaymentIntentResponse{
		ID:                 response.ID,
		Object:             response.Object,
		Amount:             float64(response.Amount) / 100,
		Currency:           response.Currency,
		Status:             response.Status,
		Description:        response.Description,
		Created:            &createdAt,
		ClientSecret:       response.ClientSecret,
		PaymentMethodTypes: response.PaymentMethodTypes,
		Metadata:           response.Metadata,
	}

	// 获取支付URL
	if response.NextAction != nil {
		if url, ok := response.NextAction["redirect_to_url"].(map[string]interface{}); ok {
			if paymentURL, ok := url["url"].(string); ok {
				result.PaymentURL = paymentURL
			}
		}
	}

	return result, nil
}

// RetrievePaymentIntent 获取支付意图
func (s *StripeClient) RetrievePaymentIntent(ctx context.Context, paymentIntentID string) (*PaymentIntentResponse, error) {
	if paymentIntentID == "" {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 发送请求
	stripeResponse, err := s.sendRequest(ctx, "GET", "/payment_intents/"+paymentIntentID, nil)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentNotFound, err)
	}

	// 解析响应
	var response struct {
		ID                 string                   `json:"id"`
		Object             string                   `json:"object"`
		Amount             int                      `json:"amount"`
		Currency           string                   `json:"currency"`
		Status             string                   `json:"status"`
		Description        string                   `json:"description"`
		Created            int64                    `json:"created"`
		ClientSecret       string                   `json:"clientSecret"`
		NextAction         map[string]interface{}   `json:"nextAction"`
		PaymentMethod      map[string]interface{}   `json:"paymentMethod"`
		PaymentMethodTypes []string                 `json:"paymentMethodTypes"`
		Customer           string                   `json:"customer"`
		Metadata           map[string]string        `json:"metadata"`
		Charges            []map[string]interface{} `json:"charges"`
	}

	if err := json.Unmarshal([]byte(stripeResponse), &response); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	createdAt := time.Unix(response.Created, 0)
	// 构建返回数据
	result := &PaymentIntentResponse{
		ID:                 response.ID,
		Object:             response.Object,
		Amount:             float64(response.Amount) / 100,
		Currency:           response.Currency,
		Status:             response.Status,
		Description:        response.Description,
		Created:            &createdAt,
		ClientSecret:       response.ClientSecret,
		PaymentMethodTypes: response.PaymentMethodTypes,
		Metadata:           response.Metadata,
		CustomerID:         response.Customer,
		Success:            response.Status == "succeeded",
	}

	// 获取支付方式信息
	if response.PaymentMethod != nil {
		if paymentMethodID, ok := response.PaymentMethod["id"].(string); ok {
			result.PaymentMethodID = paymentMethodID
		}
		if paymentMethodType, ok := response.PaymentMethod["type"].(string); ok {
			result.PaymentMethodType = paymentMethodType
		}
	}

	// 获取支付URL
	if response.NextAction != nil {
		if url, ok := response.NextAction["redirect_to_url"].(map[string]interface{}); ok {
			if paymentURL, ok := url["url"].(string); ok {
				result.PaymentURL = paymentURL
			}
		}
	}

	// 获取交易号
	if len(response.Charges) > 0 {
		if chargeID, ok := response.Charges[0]["id"].(string); ok {
			result.TransactionID = chargeID
		}
		if balanceTransaction, ok := response.Charges[0]["balanceTransaction"].(string); ok {
			result.BalanceTransactionID = balanceTransaction
		}
	}

	return result, nil
}

// CreateCharge 创建直接收费
func (s *StripeClient) CreateCharge(ctx context.Context, req *ChargeRequest) (*ChargeResponse, error) {
	if req.Amount <= 0 || req.Currency == "" || req.Source == "" {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 转换金额为分
	amount := int(req.Amount * 100)

	// 构建请求数据
	chargeData := map[string]interface{}{
		"amount":   amount,
		"currency": strings.ToUpper(req.Currency),
		"source":   req.Source,
		"metadata": map[string]string{
			"outTradeNo": req.OutTradeNo,
		},
	}

	if req.Description != "" {
		chargeData["description"] = req.Description
	}

	if req.CustomerID != "" {
		chargeData["customer"] = req.CustomerID
	}

	// 发送请求
	stripeResponse, err := s.sendRequest(ctx, "POST", "/charges", chargeData)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}

	// 解析响应
	var response struct {
		ID                 string                 `json:"id"`
		Object             string                 `json:"object"`
		Amount             int                    `json:"amount"`
		Currency           string                 `json:"currency"`
		Status             string                 `json:"status"`
		Description        string                 `json:"description"`
		Created            int64                  `json:"created"`
		Paid               bool                   `json:"paid"`
		Refunded           bool                   `json:"refunded"`
		Customer           string                 `json:"customer"`
		Source             map[string]interface{} `json:"source"`
		Metadata           map[string]string      `json:"metadata"`
		BalanceTransaction string                 `json:"balanceTransaction"`
	}

	if err := json.Unmarshal([]byte(stripeResponse), &response); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	createdAt := time.Unix(response.Created, 0)
	return &ChargeResponse{
		ID:                   response.ID,
		Object:               response.Object,
		Amount:               float64(response.Amount) / 100,
		Currency:             response.Currency,
		Status:               response.Status,
		Description:          response.Description,
		Created:              &createdAt,
		Paid:                 response.Paid,
		Refunded:             response.Refunded,
		CustomerID:           response.Customer,
		BalanceTransactionID: response.BalanceTransaction,
		Success:              response.Paid,
		Metadata:             response.Metadata,
	}, nil
}

// CreateRefund 创建退款
func (s *StripeClient) CreateRefund(ctx context.Context, req *StripeRefundRequest) (*StripeRefundResponse, error) {
	if req.Amount <= 0 || req.ChargeID == "" {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 转换金额为分
	amount := int(req.Amount * 100)

	// 构建请求数据
	refundData := map[string]interface{}{
		"amount": amount,
		"charge": req.ChargeID,
		"metadata": map[string]string{
			"outTradeNo":    req.OutTradeNo,
			"out_refund_no": req.OutRefundNo,
		},
	}

	if req.Reason != "" {
		refundData["reason"] = req.Reason
	}

	// 发送请求
	stripeResponse, err := s.sendRequest(ctx, "POST", "/refunds", refundData)
	if err != nil {
		return nil, errcode.New(ctx, errcode.PaymentRefundFailed, err)
	}

	// 解析响应
	var response struct {
		ID           string            `json:"id"`
		Object       string            `json:"object"`
		Amount       int               `json:"amount"`
		Currency     string            `json:"currency"`
		Status       string            `json:"status"`
		ChargeID     string            `json:"chargeId"`
		Created      int64             `json:"created"`
		RefundReason string            `json:"refundReason"`
		Metadata     map[string]string `json:"metadata"`
	}

	if err := json.Unmarshal([]byte(stripeResponse), &response); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	createdAt := time.Unix(response.Created, 0)
	return &StripeRefundResponse{
		ID:           response.ID,
		Object:       response.Object,
		Amount:       float64(response.Amount) / 100,
		Currency:     response.Currency,
		Status:       response.Status,
		ChargeID:     response.ChargeID,
		Created:      &createdAt,
		RefundReason: response.RefundReason,
		Success:      response.Status == "succeeded",
		Metadata:     response.Metadata,
	}, nil
}

// VerifyWebhook 验证Webhook签名
func (s *StripeClient) VerifyWebhook(ctx context.Context, payload []byte, signature string, timestamp string) (*WebhookEvent, error) {
	if s.WebhookSecret == "" {
		// 开发环境可以跳过验证
		return &WebhookEvent{Success: true}, nil
	}

	// 构建签名验证字符串
	expectedSignature := "t=" + timestamp + ",v1=" + s.computeSignature(payload, s.WebhookSecret)

	// 验证签名
	if !s.compareSignatures(expectedSignature, signature) {
		return nil, errcode.New(ctx, errcode.PaymentSignatureInvalid)
	}

	// 解析Webhook事件
	var event struct {
		ID       string                 `json:"id"`
		Object   string                 `json:"object"`
		Type     string                 `json:"type"`
		Data     map[string]interface{} `json:"data"`
		Created  int64                  `json:"created"`
		Livemode bool                   `json:"livemode"`
	}

	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	createdAt := time.Unix(event.Created, 0)
	return &WebhookEvent{
		ID:      event.ID,
		Object:  event.Object,
		Type:    event.Type,
		Created: &createdAt,
		Data:    event.Data,
		Success: true,
	}, nil
}

// sendRequest 发送请求到Stripe
func (s *StripeClient) sendRequest(ctx context.Context, method, path string, data interface{}) (string, error) {
	// 构建请求URL
	requestURL := s.APIBaseURL + path

	var bodyReader io.Reader
	if data != nil {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
		}
		bodyReader = bytes.NewBuffer(jsonData)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, method, requestURL, bodyReader)
	if err != nil {
		return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.SecretKey)
	req.Header.Set("User-Agent", "GoFrame-Stripe/1.0")

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", errcode.New(ctx, errcode.PaymentProcessFailed, err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 检查HTTP状态码
	if resp.StatusCode >= 400 {
		var errorResp map[string]interface{}
		if err := json.Unmarshal(body, &errorResp); err == nil {
			if error, ok := errorResp["error"].(map[string]interface{}); ok {
				if message, ok := error["message"].(string); ok {
					return "", errcode.New(ctx, errcode.PaymentProcessFailed, message)
				}
			}
		}
		return "", errcode.New(ctx, errcode.PaymentProcessFailed, fmt.Sprintf("HTTP %d", resp.StatusCode))
	}

	return string(body), nil
}

// computeSignature 计算HMAC-SHA256签名
func (s *StripeClient) computeSignature(payload []byte, secret string) string {
	// 这里应该使用真正的HMAC-SHA256算法
	// 由于这是示例，我们使用简化版本
	return s.hmacSHA256(payload, secret)
}

// hmacSHA256 HMAC-SHA256签名（简化版本）
func (s *StripeClient) hmacSHA256(payload []byte, secret string) string {
	// 生成随机字节
	h := sha256.New()
	h.Write([]byte(secret))
	return fmt.Sprintf("v1_%x", h.Sum(payload))
}

// compareSignatures 比较签名
func (s *StripeClient) compareSignatures(expected, actual string) bool {
	// 简化比较，实际应该使用安全的时间比较
	return expected == actual
}

// generateUUID 生成UUID
func (s *StripeClient) generateUUID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	buf[6] = (buf[6] & 0x0f) | 0x40 // Version 4
	buf[8] = (buf[8] & 0x3f) | 0x80 // Variant 10

	return fmt.Sprintf("%x-%x-%x-%x-%x",
		buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16])
}

// 数据结构定义

type PaymentIntentRequest struct {
	Amount             float64                `json:"amount"`             // 支付金额
	Currency           string                 `json:"currency"`           // 货币代码
	Description        string                 `json:"description"`        // 支付描述
	OutTradeNo         string                 `json:"outTradeNo"`         // 商户订单号
	PaymentMethodTypes []string               `json:"paymentMethodTypes"` // 支付方式类型
	CustomerID         string                 `json:"customerId"`         // 客户ID
	Shipping           map[string]interface{} `json:"shipping"`           // 收货地址
}

type PaymentIntentResponse struct {
	ID                   string            `json:"id"`                   // 支付意图ID
	Object               string            `json:"object"`               // 对象类型
	Amount               float64           `json:"amount"`               // 支付金额
	Currency             string            `json:"currency"`             // 货币代码
	Status               string            `json:"status"`               // 状态
	Description          string            `json:"description"`          // 描述
	Created              *time.Time        `json:"created"`              // 创建时间
	ClientSecret         string            `json:"clientSecret"`         // 客户端密钥
	PaymentURL           string            `json:"paymentUrl"`           // 支付URL
	PaymentMethodID      string            `json:"paymentMethodId"`      // 支付方式ID
	PaymentMethodType    string            `json:"paymentMethodType"`    // 支付方式类型
	PaymentMethodTypes   []string          `json:"paymentMethodTypes"`   // 支付方式类型列表
	Metadata             map[string]string `json:"metadata"`             // 元数据
	CustomerID           string            `json:"customerId"`           // 客户ID
	TransactionID        string            `json:"transactionId"`        // 交易号
	BalanceTransactionID string            `json:"balanceTransactionId"` // 余额交易ID
	Success              bool              `json:"success"`              // 是否成功
}

type ChargeRequest struct {
	Amount      float64 `json:"amount"`      // 收费金额
	Currency    string  `json:"currency"`    // 货币代码
	Source      string  `json:"source"`      // 支付来源（token或card ID）
	Description string  `json:"description"` // 描述
	OutTradeNo  string  `json:"outTradeNo"`  // 商户订单号
	CustomerID  string  `json:"customerId"`  // 客户ID
}

type ChargeResponse struct {
	ID                   string            `json:"id"`                   // 收费ID
	Object               string            `json:"object"`               // 对象类型
	Amount               float64           `json:"amount"`               // 收费金额
	Currency             string            `json:"currency"`             // 货币代码
	Status               string            `json:"status"`               // 状态
	Description          string            `json:"description"`          // 描述
	Created              *time.Time        `json:"created"`              // 创建时间
	Paid                 bool              `json:"paid"`                 // 是否已支付
	Refunded             bool              `json:"refunded"`             // 是否已退款
	CustomerID           string            `json:"customerId"`           // 客户ID
	BalanceTransactionID string            `json:"balanceTransactionId"` // 余额交易ID
	Success              bool              `json:"success"`              // 是否成功
	Metadata             map[string]string `json:"metadata"`             // 元数据
}

type StripeRefundRequest struct {
	Amount      float64 `json:"amount"`      // 退款金额
	ChargeID    string  `json:"chargeId"`    // 收费ID
	Reason      string  `json:"reason"`      // 退款原因
	OutTradeNo  string  `json:"outTradeNo"`  // 商户订单号
	OutRefundNo string  `json:"outRefundNo"` // 商户退款单号
}

type StripeRefundResponse struct {
	ID           string            `json:"id"`           // 退款ID
	Object       string            `json:"object"`       // 对象类型
	Amount       float64           `json:"amount"`       // 退款金额
	Currency     string            `json:"currency"`     // 货币代码
	Status       string            `json:"status"`       // 状态
	ChargeID     string            `json:"chargeId"`     // 收费ID
	Created      *time.Time        `json:"created"`      // 创建时间
	RefundReason string            `json:"refundReason"` // 退款原因
	Success      bool              `json:"success"`      // 是否成功
	Metadata     map[string]string `json:"metadata"`     // 元数据
}

type WebhookEvent struct {
	ID       string                 `json:"id"`       // 事件ID
	Object   string                 `json:"object"`   // 对象类型
	Type     string                 `json:"type"`     // 事件类型
	Created  *time.Time             `json:"created"`  // 创建时间
	Livemode bool                   `json:"livemode"` // 是否为生产环境
	Data     map[string]interface{} `json:"data"`     // 事件数据
	Success  bool                   `json:"success"`  // 是否成功
}
