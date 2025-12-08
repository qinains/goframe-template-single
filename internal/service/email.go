// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
)

type (
	IEmail interface {
		// SendVerificationCode 发送邮箱验证码
		SendVerificationCode(ctx context.Context, email string, purpose string) error
		// VerifyCode 验证邮箱验证码
		VerifyCode(ctx context.Context, email string, code string, purpose string) error
		// NeedSendEmailCode 检查是否需要发送验证码
		NeedSendEmailCode(ctx context.Context) (bool, error)
		// GetEmailConfig 获取邮箱配置
		GetEmailConfig(ctx context.Context) (map[string]any, error)
	}
)

var (
	localEmail IEmail
)

func Email() IEmail {
	if localEmail == nil {
		panic("implement not found for interface IEmail, forgot register?")
	}
	return localEmail
}

func RegisterEmail(i IEmail) {
	localEmail = i
}
