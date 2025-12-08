//nolint:tagliatelle
package sms

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// AliyunIntlConfigInput 阿里云国际版短信配置数据对象
type AliyunIntlConfigInput struct {
	AccessKey    string `json:"accessKey" dc:"阿里云AccessKeyId"`
	AccessSecret string `json:"accessSecret" dc:"阿里云AccessKeySecret"`
	SignName     string `json:"signName" dc:"短信签名"`
	TemplateCode string `json:"templateCode" dc:"短信模板代码"`
	Domain       string `json:"domain" dc:"API域名"`
	Version      string `json:"version" dc:"API版本"`
}

// AliyunIntlProvider 阿里云国际版短信服务提供商
type AliyunIntlProvider struct {
	accessKey    string
	accessSecret string
	signName     string
	templateCode string
}

// NewAliyunIntlProvider 创建阿里云国际版短信服务提供商实例
func NewAliyunIntlProvider(ctx context.Context) (*AliyunIntlProvider, error) {
	config, err := getAliyunIntlConfig(ctx)
	if err != nil {
		return nil, err
	}

	return &AliyunIntlProvider{
		accessKey:    config.AccessKey,
		accessSecret: config.AccessSecret,
		signName:     config.SignName,
		templateCode: config.TemplateCode,
	}, nil
}

// SendSms 发送短信
func (p *AliyunIntlProvider) SendSms(ctx context.Context, phone, code, purpose string) error {
	if p.accessKey == "" || p.accessSecret == "" || p.signName == "" || p.templateCode == "" {
		return errcode.New(ctx, errcode.SmsConfigIncomplete)
	}

	// 构建短信内容
	message := p.buildMessage(code, purpose)

	// 调用手写的阿里云国际版短信API
	return p.sendAliyunIntlSms(ctx, phone, code, message)
}

// sendAliyunIntlSms 调用阿里云国际版短信API发送短信
func (p *AliyunIntlProvider) sendAliyunIntlSms(ctx context.Context, phone, code, message string) error {
	// 阿里云国际短信API地址 - 新加坡节点
	apiURL := "https://dysmsapi.ap-southeast-1.aliyuncs.com/"

	// 构建公共参数
	commonParams := map[string]string{
		"Format":           "JSON",
		"Version":          "2018-05-01", // 国际版API版本
		"AccessKeyId":      p.accessKey,
		"SignatureMethod":  "HMAC-SHA1",
		"Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		"SignatureVersion": "1.0",
		"SignatureNonce":   fmt.Sprintf("%d", time.Now().UnixNano()),
		"Action":           "SendSms",
	}

	// 构建业务参数
	businessParams := map[string]string{
		"PhoneNumbers":  phone,
		"SignName":      p.signName,
		"TemplateCode":  p.templateCode,
		"TemplateParam": fmt.Sprintf(`{"code":"%s"}`, code),
	}

	// 合并所有参数
	allParams := make(map[string]string)
	maps.Copy(allParams, commonParams)
	maps.Copy(allParams, businessParams)

	// 生成签名
	signature, err := p.generateSignature(ctx, allParams)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	allParams["Signature"] = signature

	// 构建请求URL（GET请求）
	requestURL := apiURL + "?" + p.buildQueryString(allParams)

	// 发送HTTP GET请求
	client := g.Client()
	response, err := client.Get(ctx, requestURL)
	if err != nil {
		return errcode.New(ctx, errcode.SmsSendFailed, err)
	}

	// 检查HTTP响应状态码
	if response.StatusCode != http.StatusOK {
		return errcode.New(ctx, errcode.SmsSendFailed, "阿里云国际版短信API返回错误状态码:", response.StatusCode)
	}

	// 读取响应内容
	responseContent := response.ReadAll()
	if len(responseContent) == 0 {
		return errcode.New(ctx, errcode.SmsSendFailed, "阿里云国际版短信API响应为空")
	}

	// 记录响应内容用于调试
	g.Log().Infof(ctx, "阿里云国际版短信API响应内容: %s", string(responseContent))

	// 解析JSON响应
	type AliyunIntlSmsResponse struct {
		Code      string `json:"Code"`
		Message   string `json:"Message"`
		BizId     string `json:"BizId,omitempty"`
		RequestId string `json:"RequestId,omitempty"`
	}

	var result AliyunIntlSmsResponse
	err = gjson.Unmarshal(responseContent, &result)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 检查业务状态
	if result.Code != "OK" {
		return errcode.New(ctx, errcode.SmsSendFailed, "阿里云国际版短信发送失败:", result.Code, "-", result.Message)
	}

	// 记录成功日志
	g.Log().Infof(ctx, "阿里云国际版短信发送成功: 手机号=%s, 业务ID=%s, 请求ID=%s",
		phone, result.BizId, result.RequestId)

	return nil
}

// buildMessage 构建短信内容（英文）
func (p *AliyunIntlProvider) buildMessage(code, purpose string) string {
	switch purpose {
	case "register":
		return fmt.Sprintf("[%s] Your registration verification code is: %s. Valid for 5 minutes. If not requested, please ignore.", p.signName, code)
	case "login":
		return fmt.Sprintf("[%s] Your login verification code is: %s. Valid for 5 minutes. If not requested, please ignore.", p.signName, code)
	case "resetPassword":
		return fmt.Sprintf("[%s] Your password reset verification code is: %s. Valid for 5 minutes. If not requested, please ignore.", p.signName, code)
	default:
		return fmt.Sprintf("[%s] Your verification code is: %s. Valid for 5 minutes.", p.signName, code)
	}
}

// getAliyunIntlConfig 获取阿里云国际版短信配置
func getAliyunIntlConfig(ctx context.Context) (*AliyunIntlConfigInput, error) {
	result, err := service.Config().GetConfigByGroup(ctx, &model.GetConfigByGroupInput{
		Group: "sms",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.SmsGetConfigFailed, err)
	}

	return &AliyunIntlConfigInput{
		AccessKey:    result.Configs[consts.ConfigKeyAliyunIntlAccessKey],
		AccessSecret: result.Configs[consts.ConfigKeyAliyunIntlAccessSecret],
		SignName:     result.Configs[consts.ConfigKeyAliyunIntlSignName],
		TemplateCode: result.Configs[consts.ConfigKeyAliyunIntlTemplateCode],
		Domain:       "https://dysmsapi.aliyuncs.com",
		Version:      "2017-05-25",
	}, nil
}

// generateSignature 生成阿里云API签名（国际版）
func (p *AliyunIntlProvider) generateSignature(ctx context.Context, params map[string]string) (string, error) {
	// 1. 参数排序
	var keys []string
	for k := range params {
		if k != "Signature" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	// 2. 构建查询字符串
	var queryParts []string
	for _, key := range keys {
		value := params[key]
		// URL编码
		encodedKey := url.QueryEscape(key)
		encodedValue := url.QueryEscape(value)
		queryParts = append(queryParts, fmt.Sprintf("%s=%s", encodedKey, encodedValue))
	}
	queryString := strings.Join(queryParts, "&")

	// 3. 构建待签名字符串
	stringToSign := fmt.Sprintf("GET&%s&%s",
		url.QueryEscape("/"),
		url.QueryEscape(queryString))

	// 4. HMAC-SHA1签名
	h := hmac.New(sha1.New, []byte(p.accessSecret+"&"))
	h.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))

	return signature, nil
}

// buildQueryString 构建查询字符串（国际版）
func (p *AliyunIntlProvider) buildQueryString(params map[string]string) string {
	var keys []string
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, key := range keys {
		value := params[key]
		// 使用URL编码，但保持参数顺序
		encodedKey := url.QueryEscape(key)
		encodedValue := url.QueryEscape(value)
		parts = append(parts, fmt.Sprintf("%s=%s", encodedKey, encodedValue))
	}
	return strings.Join(parts, "&")
}
