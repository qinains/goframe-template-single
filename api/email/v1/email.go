package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	// SendVerificationCodeReq 发送邮箱验证码请求
	SendVerificationCodeReq struct {
		g.Meta  `method:"post" path:"/email/send-verification-code" summary:"发送邮箱验证码" tags:"邮箱"`
		Email   string `json:"email" dc:"邮箱地址" v:"required|email"`
		Purpose string `json:"purpose" dc:"用途: register=注册, login=登录, reset_password=重置密码" v:"required|in:register,login,reset_password"`
	}

	// SendVerificationCodeRes 发送邮箱验证码响应
	SendVerificationCodeRes struct{}

	// VerifyCodeReq 验证邮箱验证码请求
	VerifyCodeReq struct {
		g.Meta  `method:"post" path:"/email/verify-code" summary:"验证邮箱验证码" tags:"邮箱"`
		Email   string `json:"email" dc:"邮箱地址" v:"required|email"`
		Code    string `json:"code" dc:"验证码" v:"required|length:6,6"`
		Purpose string `json:"purpose" dc:"用途: register=注册, login=登录, reset_password=重置密码" v:"required|in:register,login,reset_password"`
	}

	// VerifyCodeRes 验证邮箱验证码响应
	VerifyCodeRes struct{}
)
