package sms

import (
	"context"

	"goframe-template-single/api/sms/v1"
	"goframe-template-single/internal/service"
)

// VerifySmsCode 验证短信验证码
func (c *ControllerV1) VerifySmsCode(ctx context.Context, req *v1.VerifySmsCodeReq) (res *v1.VerifySmsCodeRes, err error) {
	err = service.Sms().VerifyCode(ctx, req.Phone, req.Code, req.Purpose)
	if err != nil {
		return nil, err
	}
	return nil, nil
}
