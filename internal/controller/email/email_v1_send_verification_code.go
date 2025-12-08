package email

import (
	"context"

	v1 "goframe-template-single/api/email/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

// SendVerificationCode 发送邮箱验证码
func (c *ControllerV1) SendVerificationCode(ctx context.Context, req *v1.SendVerificationCodeReq) (res *v1.SendVerificationCodeRes, err error) {
	err = service.Email().SendVerificationCode(ctx, req.Email, req.Purpose)
	if err != nil {
		// 如果错误已经有错误码，直接返回
		if gerror.Code(err) != nil {
			return nil, err
		}

		// 根据错误消息判断错误类型
		errMsg := err.Error()
		switch errMsg {
		case "验证码发送过于频繁，请稍后再试":
			return nil, errcode.New(ctx, errcode.EmailSendTooFrequently)
		case "验证失败次数过多，请稍后再试":
			return nil, errcode.New(ctx, errcode.EmailTooManyFailures)
		case "邮箱配置不完整":
			return nil, errcode.New(ctx, errcode.EmailConfigIncomplete)
		default:
			return nil, errcode.New(ctx, errcode.EmailSendFailed)
		}
	}

	return &v1.SendVerificationCodeRes{}, nil
}
