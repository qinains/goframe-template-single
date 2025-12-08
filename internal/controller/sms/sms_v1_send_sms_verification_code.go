package sms

import (
	"context"

	v1 "goframe-template-single/api/sms/v1"
	"goframe-template-single/internal/service"
)

// SendSmsVerificationCode 发送短信验证码
func (c *ControllerV1) SendSmsVerificationCode(ctx context.Context, req *v1.SendSmsVerificationCodeReq) (res *v1.SendSmsVerificationCodeRes, err error) {
	err = service.Sms().SendVerificationCode(ctx, req.Phone, req.Purpose)
	if err != nil {
		return nil, err
	}
	return nil, nil
}
