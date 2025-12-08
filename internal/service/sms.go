// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
)

type (
	ISms interface {
		// SendVerificationCode 发送短信验证码
		SendVerificationCode(ctx context.Context, phone string, purpose string) error
		// VerifyCode 验证短信验证码
		VerifyCode(ctx context.Context, phone string, code string, purpose string) error
		// NeedSendSmsCode 检查是否需要发送短信验证码
		NeedSendSmsCode(ctx context.Context) (bool, error)
		// GetSmsConfig 获取短信配置
		GetSmsConfig(ctx context.Context) (map[string]any, error)
	}
)

var (
	localSms ISms
)

func Sms() ISms {
	if localSms == nil {
		panic("implement not found for interface ISms, forgot register?")
	}
	return localSms
}

func RegisterSms(i ISms) {
	localSms = i
}
