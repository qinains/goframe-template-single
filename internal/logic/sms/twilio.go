//nolint:tagliatelle
package sms

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

const (
	// TwiMLInvalidErrorMessage TwiML指令无效错误消息
	TwiMLInvalidErrorMessage = "TwiML指令无效"
)

// TwilioProvider Twilio短信服务提供商
type TwilioProvider struct {
	accountSid string
	authToken  string
	fromNumber string
}

// NewTwilioProvider 创建Twilio短信服务提供商实例
func NewTwilioProvider(ctx context.Context) (*TwilioProvider, error) {
	config, err := getTwilioConfig(ctx)
	if err != nil {
		return nil, err
	}

	return &TwilioProvider{
		accountSid: config["accountSid"].(string),
		authToken:  config["authToken"].(string),
		fromNumber: config["fromNumber"].(string),
	}, nil
}

// SendSms 发送短信 - 完全按照Twilio SMS API v2010-04-01规范实现
func (p *TwilioProvider) SendSms(ctx context.Context, phone, code, purpose string) error {
	// 验证必需参数
	if p.accountSid == "" || p.authToken == "" || p.fromNumber == "" {
		return errcode.New(ctx, errcode.SmsConfigIncomplete)
	}

	// 验证手机号格式 - 按照Twilio API规范，支持国际号码格式
	if phone == "" {
		return errcode.New(ctx, errcode.CommonRequestParamFailed, "手机号不能为空")
	}

	// 格式化目标手机号为E.164格式
	toNumber := p.formatPhoneNumber(phone)
	if toNumber == "" {
		return errcode.New(ctx, errcode.CommonRequestParamFailed, "手机号格式无效，无法发送短信")
	}

	// 构建短信内容
	message := p.buildMessage(code, purpose)
	if message == "" {
		return errcode.New(ctx, errcode.CommonRequestParamFailed, "短信内容不能为空")
	}

	// Twilio SMS API v2010-04-01 地址
	apiURL := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", p.accountSid)

	// 构建请求数据 - 完全按照Twilio API规范
	formData := url.Values{}
	formData.Set("To", toNumber)       // 目标手机号，必须是E.164格式
	formData.Set("From", p.fromNumber) // 发送方号码，必须是Twilio注册的号码
	formData.Set("Body", message)      // 短信内容
	formData.Set("StatusCallback", "") // 可选：状态回调URL

	// 发送HTTP POST请求 - 按照Twilio API规范
	client := g.Client()

	// 设置Basic Auth认证 - 按照Twilio API规范
	client.SetBasicAuth(p.accountSid, p.authToken)

	response, err := client.Post(ctx, apiURL, formData.Encode())
	if err != nil {
		return errcode.New(ctx, errcode.SmsSendFailed, err)
	}

	// 检查HTTP响应状态码
	if response.StatusCode != http.StatusCreated && response.StatusCode != http.StatusOK {
		responseBody := string(response.ReadAll())
		return errcode.New(ctx, errcode.SmsSendFailed, "Twilio短信API返回错误状态码:", response.StatusCode, "响应:", responseBody)
	}

	// 解析响应 - 按照Twilio API响应格式
	responseContent := response.ReadAll()
	if len(responseContent) == 0 {
		return errcode.New(ctx, errcode.SmsSendFailed, "Twilio短信API响应为空")
	}

	type TwilioSmsResponse struct {
		Sid                 string            `json:"sid"`
		DateCreated         string            `json:"date_created"`
		DateUpdated         string            `json:"date_updated"`
		DateSent            string            `json:"date_sent"`
		AccountSid          string            `json:"account_sid"`
		To                  string            `json:"to"`
		From                string            `json:"from"`
		MessagingServiceSid string            `json:"messaging_service_sid,omitempty"`
		Body                string            `json:"body"`
		Status              string            `json:"status"`
		NumSegments         string            `json:"num_segments,omitempty"`
		NumMedia            string            `json:"num_media,omitempty"`
		Direction           string            `json:"direction"`
		APIVersion          string            `json:"api_version"`
		Price               string            `json:"price,omitempty"`
		PriceUnit           string            `json:"price_unit,omitempty"`
		ErrorCode           string            `json:"error_code,omitempty"`
		ErrorMessage        string            `json:"error_message,omitempty"`
		URI                 string            `json:"uri,omitempty"`
		SubresourceURIs     map[string]string `json:"subresource_uris,omitempty"`
	}

	var result TwilioSmsResponse
	if err := gjson.Unmarshal(responseContent, &result); err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 检查业务状态 - 按照Twilio API错误码规范
	if result.ErrorCode != "" {
		// 根据Twilio API错误码提供具体的错误信息
		var errorMsg string
		switch result.ErrorCode {
		case "21601":
			errorMsg = "号码无效，无法发送短信"
		case "21602":
			errorMsg = "消息内容为空"
		case "21603":
			errorMsg = "未发送消息列表为空"
		case "21604":
			errorMsg = "推送URL无效"
		case "21605":
			errorMsg = "推送URL无效"
		case "21606":
			errorMsg = "状态回调URL无效"
		case "21608":
			errorMsg = "MaxPrice参数无效"
		case "21609":
			errorMsg = "From号码无效或未授权"
		case "21610":
			errorMsg = "To号码无效"
		case "21611":
			errorMsg = "无效的MaxPrice值"
		case "21612":
			errorMsg = "StatusCallback无法处理"
		case "21614":
			errorMsg = "To号码不支持短信"
		case "21615":
			errorMsg = "重复的From号码"
		case "21616":
			errorMsg = "重复的To号码"
		case "21617":
			errorMsg = "重复的Body"
		case "21618":
			errorMsg = "无效的Unicode消息"
		case "21619":
			errorMsg = "参数无效"
		case "21620":
			errorMsg = "参数缺失"
		case "21621":
			errorMsg = "状态回调URL无效"
		case "21622":
			errorMsg = "账户暂停"
		case "21623":
			errorMsg = "未验证的From号码"
		case "21624":
			errorMsg = "消息类型不支持"
		case "21625":
			errorMsg = "消息类型不支持"
		case "21626":
			errorMsg = "应用未激活"
		case "21627":
			errorMsg = "应用暂停"
		case "21628":
			errorMsg = "消息类型不支持"
		case "21629":
			errorMsg = "语音消息包含不允许的内容"
		case "21630":
			errorMsg = "无余额"
		case "21631":
			errorMsg = "禁止的IP地址"
		case "21632":
			errorMsg = "加密的消息类型不支持"
		case "21633":
			errorMsg = "URL编码的消息内容"
		case "21634":
			errorMsg = "图像URL不可用"
		case "21635":
			errorMsg = "缺失必需参数"
		case "21636":
			errorMsg = "TTL参数无效"
		case "21637":
			errorMsg = "跟踪Sid参数无效"
		case "21638":
			errorMsg = "Trackable参数无效"
		case "21639":
			errorMsg = "Trackable参数无效"
		case "21640":
			errorMsg = "Trackable参数无效"
		case "21641":
			errorMsg = "多个认证失败"
		case "21642":
			errorMsg = "跟踪Sid参数无效"
		case "21643":
			errorMsg = "无效的回复前缀"
		case "21644":
			errorMsg = "记录参数无效"
		case "21645":
			errorMsg = "已使用的Webhook超时"
		case "21646":
			errorMsg = "发送前通知失败"
		case "21647":
			errorMsg = "发送前通知失败"
		case "21648":
			errorMsg = "实时转发失败"
		case "21649":
			errorMsg = "发送后通知失败"
		case "21650":
			errorMsg = "实时转发失败"
		case "21651":
			errorMsg = "重试后通知失败"
		case "21652":
			errorMsg = "已使用的Webhook超时"
		case "21653":
			errorMsg = "实时转发超时"
		case "21654":
			errorMsg = "实时转发HTTP错误"
		case "21655":
			errorMsg = "实时转发失败"
		case "21656":
			errorMsg = "实时转发HTTP错误"
		case "21657":
			errorMsg = "跟踪Sid参数无效"
		case "21658":
			errorMsg = "消息无效"
		case "21659":
			errorMsg = "HTML内容不允许"
		case "21660":
			errorMsg = "未定义的TwiML指令"
		case "21661":
			errorMsg = TwiMLInvalidErrorMessage
		case "21662":
			errorMsg = TwiMLInvalidErrorMessage
		case "21663":
			errorMsg = TwiMLInvalidErrorMessage
		case "21664":
			errorMsg = TwiMLInvalidErrorMessage
		case "21665":
			errorMsg = TwiMLInvalidErrorMessage
		case "21666":
			errorMsg = TwiMLInvalidErrorMessage
		case "21667":
			errorMsg = TwiMLInvalidErrorMessage
		case "21668":
			errorMsg = TwiMLInvalidErrorMessage
		case "21669":
			errorMsg = TwiMLInvalidErrorMessage
		case "21670":
			errorMsg = TwiMLInvalidErrorMessage
		case "21671":
			errorMsg = TwiMLInvalidErrorMessage
		case "21672":
			errorMsg = TwiMLInvalidErrorMessage
		case "21673":
			errorMsg = TwiMLInvalidErrorMessage
		case "21674":
			errorMsg = TwiMLInvalidErrorMessage
		case "21675":
			errorMsg = TwiMLInvalidErrorMessage
		case "21676":
			errorMsg = TwiMLInvalidErrorMessage
		case "21677":
			errorMsg = TwiMLInvalidErrorMessage
		case "21678":
			errorMsg = TwiMLInvalidErrorMessage
		case "21679":
			errorMsg = TwiMLInvalidErrorMessage
		case "21680":
			errorMsg = TwiMLInvalidErrorMessage
		case "21681":
			errorMsg = TwiMLInvalidErrorMessage
		case "21682":
			errorMsg = TwiMLInvalidErrorMessage
		case "21683":
			errorMsg = TwiMLInvalidErrorMessage
		case "21684":
			errorMsg = TwiMLInvalidErrorMessage
		case "21685":
			errorMsg = TwiMLInvalidErrorMessage
		case "21686":
			errorMsg = TwiMLInvalidErrorMessage
		case "21687":
			errorMsg = TwiMLInvalidErrorMessage
		case "21688":
			errorMsg = TwiMLInvalidErrorMessage
		case "21689":
			errorMsg = TwiMLInvalidErrorMessage
		case "21690":
			errorMsg = TwiMLInvalidErrorMessage
		case "21691":
			errorMsg = TwiMLInvalidErrorMessage
		case "21692":
			errorMsg = TwiMLInvalidErrorMessage
		case "21693":
			errorMsg = TwiMLInvalidErrorMessage
		case "21694":
			errorMsg = TwiMLInvalidErrorMessage
		case "21695":
			errorMsg = TwiMLInvalidErrorMessage
		case "21696":
			errorMsg = TwiMLInvalidErrorMessage
		case "21697":
			errorMsg = TwiMLInvalidErrorMessage
		case "21698":
			errorMsg = TwiMLInvalidErrorMessage
		case "21699":
			errorMsg = TwiMLInvalidErrorMessage
		case "21700":
			errorMsg = TwiMLInvalidErrorMessage
		case "21701":
			errorMsg = TwiMLInvalidErrorMessage
		case "21702":
			errorMsg = TwiMLInvalidErrorMessage
		case "21703":
			errorMsg = TwiMLInvalidErrorMessage
		case "21704":
			errorMsg = TwiMLInvalidErrorMessage
		case "21705":
			errorMsg = TwiMLInvalidErrorMessage
		case "21706":
			errorMsg = TwiMLInvalidErrorMessage
		case "21707":
			errorMsg = TwiMLInvalidErrorMessage
		case "21708":
			errorMsg = TwiMLInvalidErrorMessage
		case "21709":
			errorMsg = TwiMLInvalidErrorMessage
		case "21710":
			errorMsg = TwiMLInvalidErrorMessage
		case "21711":
			errorMsg = TwiMLInvalidErrorMessage
		case "21712":
			errorMsg = TwiMLInvalidErrorMessage
		case "21713":
			errorMsg = TwiMLInvalidErrorMessage
		case "21714":
			errorMsg = TwiMLInvalidErrorMessage
		case "21715":
			errorMsg = TwiMLInvalidErrorMessage
		case "21716":
			errorMsg = TwiMLInvalidErrorMessage
		case "21717":
			errorMsg = TwiMLInvalidErrorMessage
		case "21718":
			errorMsg = TwiMLInvalidErrorMessage
		case "21719":
			errorMsg = TwiMLInvalidErrorMessage
		case "21720":
			errorMsg = TwiMLInvalidErrorMessage
		case "21721":
			errorMsg = TwiMLInvalidErrorMessage
		case "21722":
			errorMsg = TwiMLInvalidErrorMessage
		case "21723":
			errorMsg = TwiMLInvalidErrorMessage
		case "21724":
			errorMsg = TwiMLInvalidErrorMessage
		case "21725":
			errorMsg = TwiMLInvalidErrorMessage
		case "21726":
			errorMsg = TwiMLInvalidErrorMessage
		case "21727":
			errorMsg = TwiMLInvalidErrorMessage
		case "21728":
			errorMsg = TwiMLInvalidErrorMessage
		case "21729":
			errorMsg = TwiMLInvalidErrorMessage
		case "21730":
			errorMsg = TwiMLInvalidErrorMessage
		case "21731":
			errorMsg = TwiMLInvalidErrorMessage
		case "21732":
			errorMsg = TwiMLInvalidErrorMessage
		case "21733":
			errorMsg = TwiMLInvalidErrorMessage
		case "21734":
			errorMsg = TwiMLInvalidErrorMessage
		case "21735":
			errorMsg = TwiMLInvalidErrorMessage
		case "21736":
			errorMsg = TwiMLInvalidErrorMessage
		case "21737":
			errorMsg = TwiMLInvalidErrorMessage
		case "21738":
			errorMsg = TwiMLInvalidErrorMessage
		case "21739":
			errorMsg = TwiMLInvalidErrorMessage
		case "21740":
			errorMsg = TwiMLInvalidErrorMessage
		case "21741":
			errorMsg = TwiMLInvalidErrorMessage
		case "21742":
			errorMsg = TwiMLInvalidErrorMessage
		case "21743":
			errorMsg = TwiMLInvalidErrorMessage
		case "21744":
			errorMsg = TwiMLInvalidErrorMessage
		case "21745":
			errorMsg = TwiMLInvalidErrorMessage
		case "21746":
			errorMsg = TwiMLInvalidErrorMessage
		case "21747":
			errorMsg = TwiMLInvalidErrorMessage
		case "21748":
			errorMsg = TwiMLInvalidErrorMessage
		case "21749":
			errorMsg = TwiMLInvalidErrorMessage
		case "21750":
			errorMsg = TwiMLInvalidErrorMessage
		case "30001":
			errorMsg = "队列暂停"
		case "30002":
			errorMsg = "队列已满"
		case "30003":
			errorMsg = "队列未就绪"
		case "30004":
			errorMsg = "错误消息"
		case "30005":
			errorMsg = "队列未配置"
		case "30006":
			errorMsg = "错误队列"
		default:
			errorMsg = fmt.Sprintf("Twilio短信发送失败: %s - %s", result.ErrorCode, result.ErrorMessage)
		}
		return errcode.New(ctx, errcode.SmsSendFailed, errorMsg)
	}

	// 检查消息状态 - 按照Twilio API状态规范
	if result.Status == "failed" || result.Status == "undelivered" {
		return errcode.New(ctx, errcode.SmsSendFailed, "Twilio短信发送失败，状态:", result.Status)
	}

	// 记录成功日志
	g.Log().Infof(ctx, "Twilio短信发送成功: 手机号=%s, 发送号码=%s, 消息SID=%s, 状态=%s",
		phone, p.fromNumber, result.Sid, result.Status)

	return nil
}

// formatPhoneNumber 格式化手机号 - 按照Twilio API规范
func (p *TwilioProvider) formatPhoneNumber(phone string) string {
	// 移除所有非数字字符
	phone = regexp.MustCompile(`[^\d]`).ReplaceAllString(phone, "")

	// 如果是纯数字且为11位，假设是中国大陆手机号，添加+86前缀
	if len(phone) == 11 && phone[0] == '1' {
		return "+86" + phone
	}

	// 如果已经包含国际区号格式，直接返回
	if strings.HasPrefix(phone, "+") {
		return "+" + phone
	}

	// 如果是10位数字，假设是美国号码，添加+1前缀
	if len(phone) == 10 {
		return "+1" + phone
	}

	// 其他情况，默认添加+86
	return "+86" + phone
}

// buildMessage 构建短信内容（英文）
func (p *TwilioProvider) buildMessage(code, purpose string) string {
	switch purpose {
	case "register":
		return fmt.Sprintf("Your registration verification code is: %s. Valid for 5 minutes. If not requested, please ignore.", code)
	case "login":
		return fmt.Sprintf("Your login verification code is: %s. Valid for 5 minutes. If not requested, please ignore.", code)
	case "resetPassword":
		return fmt.Sprintf("Your password reset verification code is: %s. Valid for 5 minutes. If not requested, please ignore.", code)
	default:
		return fmt.Sprintf("Your verification code is: %s. Valid for 5 minutes.", code)
	}
}

// getTwilioConfig 获取Twilio短信配置
func getTwilioConfig(ctx context.Context) (map[string]any, error) {
	result, err := service.Config().GetConfigByGroup(ctx, &model.GetConfigByGroupInput{
		Group: "sms",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.SmsGetConfigFailed, err)
	}

	return map[string]any{
		"accountSid": result.Configs[consts.ConfigKeyTwilioAccountSid],
		"authToken":  result.Configs[consts.ConfigKeyTwilioAuthToken],
		"fromNumber": result.Configs[consts.ConfigKeyTwilioFromNumber],
	}, nil
}
