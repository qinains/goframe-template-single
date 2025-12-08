package email

import (
	"context"

	v1 "goframe-template-single/api/email/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

// VerifyCode 验证邮箱验证码
func (c *ControllerV1) VerifyCode(ctx context.Context, req *v1.VerifyCodeReq) (res *v1.VerifyCodeRes, err error) {
	err = service.Email().VerifyCode(ctx, req.Email, req.Code, req.Purpose)
	if err != nil {
		// 如果错误已经有错误码，直接返回
		if gerror.Code(err) != nil {
			return nil, err
		}

		// 根据错误消息判断错误类型
		errMsg := err.Error()
		switch errMsg {
		case "验证码已过期或不存在":
			return nil, errcode.New(ctx, errcode.EmailVerificationCodeExpired)
		case "验证码错误":
			return nil, errcode.New(ctx, errcode.EmailVerificationCodeInvalid)
		default:
			return nil, errcode.New(ctx, errcode.EmailVerificationCodeInvalid)
		}
	}

	return &v1.VerifyCodeRes{}, nil
}
