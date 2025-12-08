package sms

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// TencentProvider 腾讯云短信服务提供商
type TencentProvider struct {
	secretId   string
	secretKey  string
	signName   string
	templateId string
}

// NewTencentProvider 创建腾讯云短信服务提供商实例
func NewTencentProvider(ctx context.Context) (*TencentProvider, error) {
	config, err := getTencentConfig(ctx)
	if err != nil {
		return nil, err
	}

	return &TencentProvider{
		secretId:   config.SecretId,
		secretKey:  config.SecretKey,
		signName:   config.SignName,
		templateId: config.TemplateId,
	}, nil
}

// SendSms 发送短信
func (p *TencentProvider) SendSms(ctx context.Context, phone, code, purpose string) error {
	if p.secretId == "" || p.secretKey == "" || p.signName == "" || p.templateId == "" {
		return errcode.New(ctx, errcode.SmsConfigIncomplete)
	}

	// 构建短信内容
	message := p.buildMessage(code, purpose)

	// 这里应该调用腾讯云短信服务API
	// 当前版本为基础实现，完整版本需要集成腾讯云SDK
	g.Log().Infof(ctx, "准备发送腾讯云短信: 手机号=%s, 签名=%s, 模板ID=%s, 内容=%s",
		phone, p.signName, p.templateId, message)

	// 调用腾讯云短信服务
	return p.sendSmsRequest(ctx, phone, message)
}

// buildMessage 构建短信内容
func (p *TencentProvider) buildMessage(code, purpose string) string {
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

// TencentConfigInput 腾讯云短信配置数据对象
type TencentConfigInput struct {
	SecretId   string `json:"secretId" dc:"腾讯云SecretId"`
	SecretKey  string `json:"secretKey" dc:"腾讯云SecretKey"`
	SignName   string `json:"signName" dc:"短信签名"`
	TemplateId string `json:"templateId" dc:"短信模板ID"`
}

// getTencentConfig 获取腾讯云短信配置
func getTencentConfig(ctx context.Context) (*TencentConfigInput, error) {
	// 获取sms组的所有配置
	configGroup, err := service.Config().GetConfigByGroup(ctx, &model.GetConfigByGroupInput{
		Group: "sms",
	})
	if err != nil {
		return nil, err
	}

	configs := configGroup.Configs
	return &TencentConfigInput{
		SecretId:   configs[consts.ConfigKeyTencentSecretId],
		SecretKey:  configs[consts.ConfigKeyTencentSecretKey],
		SignName:   configs[consts.ConfigKeyTencentSignName],
		TemplateId: configs[consts.ConfigKeyTencentTemplateId],
	}, nil
}

// sendSmsRequest 发送短信请求到腾讯云服务
func (p *TencentProvider) sendSmsRequest(ctx context.Context, phone, message string) error {
	// 注意：当前版本为基础实现，生产环境需要集成腾讯云SDK
	// 这里应该调用实际的腾讯云短信API
	/*
		// 完整版本需要实现的代码：
		// 1. 导入腾讯云SDK
		// 2. 创建认证凭证
		// 3. 调用短信发送接口
		// 4. 处理响应结果
	*/

	// 记录发送日志
	g.Log().Infof(ctx, "短信发送请求已提交: 手机号=%s", phone)

	// 当前版本仅记录日志，实际发送需要在生产环境中集成SDK
	// 返回nil表示发送成功，实际应用中需要处理真实API响应
	return nil
}
