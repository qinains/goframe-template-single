package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	// SendSmsVerificationCodeReq 发送短信验证码请求
	SendSmsVerificationCodeReq struct {
		g.Meta  `method:"post" path:"/sms/send-verification-code" summary:"发送短信验证码" tags:"短信"`
		Phone   string `json:"phone" dc:"手机号码，支持国际格式如+8613152500607" v:"required|regex:^\\+?[1-9]\\d{1,14}$"`
		Purpose string `json:"purpose" dc:"用途: register=注册, login=登录, reset_password=重置密码" v:"required|in:register,login,reset_password"`
	}

	// SendSmsVerificationCodeRes 发送短信验证码响应
	SendSmsVerificationCodeRes struct{}

	// VerifySmsCodeReq 验证短信验证码请求
	VerifySmsCodeReq struct {
		g.Meta  `method:"post" path:"/sms/verify-code" summary:"验证短信验证码" tags:"短信"`
		Phone   string `json:"phone" dc:"手机号码，支持国际格式如+8613152500607" v:"required|regex:^\\+?[1-9]\\d{1,14}$"`
		Code    string `json:"code" dc:"验证码" v:"required|length:6,6"`
		Purpose string `json:"purpose" dc:"用途: register=注册, login=登录, reset_password=重置密码" v:"required|in:register,login,reset_password"`
	}

	// VerifySmsCodeRes 验证短信验证码响应
	VerifySmsCodeRes struct{}
)
