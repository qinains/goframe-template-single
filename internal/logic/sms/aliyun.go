//nolint:tagliatelle
package sms

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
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

// NewAliyunSmsRequest 创建阿里云短信请求
func NewAliyunSmsRequest(accessKey, phone, signName, templateCode, code string) *model.AliyunSmsRequest {
	return &model.AliyunSmsRequest{
		Format:           "JSON",
		Version:          "2017-05-25",
		AccessKeyId:      accessKey,
		SignatureMethod:  "HMAC-SHA1",
		Timestamp:        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		SignatureVersion: "1.0",
		SignatureNonce:   generateNonce(),
		Action:           "SendSms",
		PhoneNumbers:     phone,
		SignName:         signName,
		TemplateCode:     templateCode,
		TemplateParam:    &model.AliyunTemplateParam{Code: code},
		OutId:            "",
	}
}

// generateNonce 生成随机数
func generateNonce() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// AliyunConfigInput 阿里云短信配置数据对象
type AliyunConfigInput struct {
	AccessKey    string `json:"accessKey" dc:"阿里云AccessKeyId"`
	AccessSecret string `json:"accessSecret" dc:"阿里云AccessKeySecret"`
	SignName     string `json:"signName" dc:"短信签名"`
	TemplateCode string `json:"templateCode" dc:"短信模板代码"`
	Domain       string `json:"domain" dc:"API域名"`
	Version      string `json:"version" dc:"API版本"`
}

// AliyunProvider 阿里云短信服务提供商
type AliyunProvider struct {
	accessKey    string
	accessSecret string
	signName     string
	templateCode string
}

// NewAliyunProvider 创建阿里云短信服务提供商实例
func NewAliyunProvider(ctx context.Context) (*AliyunProvider, error) {
	config, err := getAliyunConfig(ctx)
	if err != nil {
		return nil, err
	}

	return &AliyunProvider{
		accessKey:    config.AccessKey,
		accessSecret: config.AccessSecret,
		signName:     config.SignName,
		templateCode: config.TemplateCode,
	}, nil
}

// SendSms 发送短信
func (p *AliyunProvider) SendSms(ctx context.Context, phone, code, purpose string) error {
	if p.accessKey == "" || p.accessSecret == "" || p.signName == "" || p.templateCode == "" {
		return errcode.New(ctx, errcode.SmsConfigIncomplete)
	}

	// 构建短信内容
	message := p.buildMessage(code, purpose)

	// 调用手写的阿里云短信API
	return p.sendAliyunSms(ctx, phone, code, message)
}

// sendAliyunSms 调用阿里云短信API发送短信
func (p *AliyunProvider) sendAliyunSms(ctx context.Context, phone, code, purpose string) error {
	// 验证必需参数
	if p.accessKey == "" || p.accessSecret == "" || p.signName == "" || p.templateCode == "" {
		return errcode.New(ctx, errcode.SmsConfigIncomplete)
	}

	// 验证手机号格式（中国大陆手机号）
	if len(phone) != 11 || phone[0] != '1' {
		return errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	// 阿里云短信服务API v2.0 地址
	apiURL := "https://dysmsapi.aliyuncs.com/"

	// 构建请求参数 - 使用强类型结构
	requestParams := NewAliyunSmsRequest(p.accessKey, phone, p.signName, p.templateCode, code)

	// 转换为map[string]string用于签名
	stringParams := requestParams.ToMap()

	// 生成签名 - 完全按照阿里云API签名算法
	signature, err := p.generateAliyunSignature(stringParams)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	stringParams["Signature"] = signature

	// 构建请求URL（GET请求）- 按照阿里云API规范
	requestURL := apiURL + "?" + p.buildAliyunQueryString(stringParams)

	// 发送HTTP GET请求 - 按照阿里云API要求
	client := g.Client()
	response, err := client.Get(ctx, requestURL)
	if err != nil {
		return errcode.New(ctx, errcode.SmsSendFailed, err)
	}

	// 检查HTTP响应状态码
	if response.StatusCode != http.StatusOK {
		responseBody := string(response.ReadAll())
		return errcode.New(ctx, errcode.SmsSendFailed, "阿里云短信API返回错误状态码:", response.StatusCode, "响应:", responseBody)
	}

	// 解析响应 - 按照阿里云API响应格式
	responseContent := response.ReadAll()
	if len(responseContent) == 0 {
		return errcode.New(ctx, errcode.SmsSendFailed, "阿里云短信API响应为空")
	}

	type AliyunSmsResponse struct {
		Code      string `json:"Code"`
		Message   string `json:"Message"`
		BizId     string `json:"BizId,omitempty"`
		RequestId string `json:"RequestId,omitempty"`
	}

	var result AliyunSmsResponse
	if err := gjson.Unmarshal(responseContent, &result); err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 检查业务状态 - 按照阿里云API错误码规范
	if result.Code != "OK" {
		// 根据阿里云API错误码提供具体的错误信息
		var errorMsg string
		switch result.Code {
		case "isv.BUSINESS_LIMIT_CONTROL":
			errorMsg = "业务限流，请稍后重试"
		case "isv.INVALID_JSON_PARAM":
			errorMsg = "JSON参数不合法"
		case "isv.INVALID_PARAMETERS":
			errorMsg = "参数异常"
		case "isv.MOBILE_NUMBER_ILLEGAL":
			errorMsg = "手机号码格式错误"
		case "isv.PARAM_NOT_SUPPORT":
			errorMsg = "参数不支持"
		case "isv.PRODUCT_UN_SUBSCRIPT":
			errorMsg = "服务未开通"
		case "isv.RAM_PERMISSION_DENY":
			errorMsg = "RAM权限不足"
		case "isv.SIGN_NAME_ILLEGAL":
			errorMsg = "短信签名不合法"
		case "isv.TEMPLATE_MISSING_PARAMETERS":
			errorMsg = "短信模板缺少变量"
		case "isv.TEMPLATE_ILLEGAL":
			errorMsg = "短信模板不合法"
		case "isv.AMOUNT_NOT_ENOUGH":
			errorMsg = "账户余额不足"
		default:
			errorMsg = fmt.Sprintf("阿里云短信发送失败: %s - %s", result.Code, result.Message)
		}
		return errcode.New(ctx, errcode.SmsSendFailed, errorMsg)
	}

	// 记录成功日志
	g.Log().Infof(ctx, "阿里云短信发送成功: 手机号=%s, 业务ID=%s, 请求ID=%s, 模板CODE=%s",
		phone, result.BizId, result.RequestId, p.templateCode)

	return nil
}

// buildMessage 构建短信内容
func (p *AliyunProvider) buildMessage(code, purpose string) string {
	switch purpose {
	case "register":
		return fmt.Sprintf("【%s】您的注册验证码是：%s，请在5分钟内使用。如非本人操作，请忽略此短信。", p.signName, code)
	case "login":
		return fmt.Sprintf("【%s】您的登录验证码是：%s，请在5分钟内使用。如非本人操作，请忽略此短信。", p.signName, code)
	case "resetPassword":
		return fmt.Sprintf("【%s】您的重置密码验证码是：%s，请在5分钟内使用。如非本人操作，请忽略此短信。", p.signName, code)
	default:
		return fmt.Sprintf("【%s】您的验证码是：%s，请在5分钟内使用。", p.signName, code)
	}
}

// getAliyunConfig 获取阿里云短信配置
func getAliyunConfig(ctx context.Context) (*AliyunConfigInput, error) {
	result, err := service.Config().GetConfigByGroup(ctx, &model.GetConfigByGroupInput{
		Group: "sms",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.SmsGetConfigFailed, err)
	}

	return &AliyunConfigInput{
		AccessKey:    result.Configs[consts.ConfigKeyAliyunAccessKey],
		AccessSecret: result.Configs[consts.ConfigKeyAliyunAccessSecret],
		SignName:     result.Configs[consts.ConfigKeyAliyunSignName],
		TemplateCode: result.Configs[consts.ConfigKeyAliyunTemplateCode],
		Domain:       "https://dysmsapi.aliyuncs.com",
		Version:      "2017-05-25",
	}, nil
}

// generateAliyunSignature 生成阿里云API签名 - 完全按照阿里云API签名算法规范
func (p *AliyunProvider) generateAliyunSignature(params map[string]string) (string, error) {
	// 1. 参数排序 - 按照阿里云API规范，参数按字典序排序
	var keys []string
	for k := range params {
		if k != "Signature" { // 签名本身不参与签名
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	// 2. 构建查询字符串 - 按照阿里云API规范
	var queryParts []string
	for _, key := range keys {
		value := params[key]
		// 按照阿里云API规范进行URL编码
		encodedKey := url.QueryEscape(key)
		encodedValue := url.QueryEscape(value)
		queryParts = append(queryParts, fmt.Sprintf("%s=%s", encodedKey, encodedValue))
	}
	queryString := strings.Join(queryParts, "&")

	// 3. 构建待签名字符串 - 完全按照阿里云API规范
	// 格式：HTTPMethod&percentEncode(URI)&percentEncode(queryString)
	stringToSign := fmt.Sprintf("GET&%s&%s",
		url.QueryEscape("/"), // URI，对于阿里云短信API，这里是根路径
		url.QueryEscape(queryString))

	// 4. HMAC-SHA1签名 - 按照阿里云API规范
	// 注意：AccessKeySecret后面需要加上英文和号(&)
	keyForSign := p.accessSecret + "&"
	h := hmac.New(sha1.New, []byte(keyForSign))
	h.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))

	return signature, nil
}

// buildAliyunQueryString 构建阿里云API查询字符串 - 按照阿里云API规范
func (p *AliyunProvider) buildAliyunQueryString(params map[string]string) string {
	// 按照阿里云API规范，参数按字典序排序
	var keys []string
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, key := range keys {
		value := params[key]
		// 按照阿里云API规范进行URL编码
		encodedKey := url.QueryEscape(key)
		encodedValue := url.QueryEscape(value)
		parts = append(parts, fmt.Sprintf("%s=%s", encodedKey, encodedValue))
	}
	return strings.Join(parts, "&")
}
