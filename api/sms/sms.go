// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package sms

import (
	"context"

	"goframe-template-single/api/sms/v1"
)

type ISmsV1 interface {
	SendSmsVerificationCode(ctx context.Context, req *v1.SendSmsVerificationCodeReq) (res *v1.SendSmsVerificationCodeRes, err error)
	VerifySmsCode(ctx context.Context, req *v1.VerifySmsCodeReq) (res *v1.VerifySmsCodeRes, err error)
}
