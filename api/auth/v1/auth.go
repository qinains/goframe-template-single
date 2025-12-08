package v1

import (
	"goframe-template-single/internal/consts"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// =================================================================
// OAuth2 相关接口
// =================================================================

// TokenReq OAuth2 令牌请求
type TokenReq struct {
	g.Meta       `mime:"application/x-www-form-urlencoded" method:"post" path:"/auth/oauth2/token" summary:"OAuth2 Client Credentials授权获取访问令牌" tags:"认证授权"`
	GrantType    string `json:"grantType" dc:"授权类型，固定值: client_credentials" v:"required" form:"grantType"`
	ClientId     string `json:"clientId" dc:"客户端标识符，可通过HTTP Basic Authentication传递" v:"required" form:"clientId"`
	ClientSecret string `json:"clientSecret" dc:"客户端密钥，可通过HTTP Basic Authentication传递" v:"required" form:"clientSecret"`
	User         string `json:"user" dc:"用户标识，可选" form:"user"`
	Scope        string `json:"scope" dc:"请求的权限范围，多个用空格分隔" form:"scope"`
}

// TokenClaim JWT 令牌声明
type TokenClaim struct {
	// JWT标准字段
	JTI string `json:"jti,omitempty" dc:"JWT Id，令牌的唯一标识符"`
	ISS string `json:"iss,omitempty" dc:"Issuer，令牌的发行者"`
	SUB string `json:"sub,omitempty" dc:"Subject，令牌的主题"`
	AUD string `json:"aud,omitempty" dc:"Audience，令牌的目标受众"`
	IAT int64  `json:"iat,omitempty" dc:"Issued At，令牌的发行时间"`
	EXP int64  `json:"exp,omitempty" dc:"Expiration Time，令牌的过期时间"`

	// 其他可选字段
	CNF map[string]any `json:"cnf,omitempty" dc:"Confirmation，令牌确认信息"`
}

// TokenRes OAuth2 令牌响应
type TokenRes struct {
	g.Meta      `mime:"application/json"`
	AccessToken string `json:"accessToken" dc:"访问令牌"`
	TokenType   string `json:"tokenType" dc:"令牌类型，固定值: bearer"`
	ExpiresIn   int64  `json:"expiresIn" dc:"过期时间（秒）"`
	Scope       string `json:"scope,omitempty" dc:"权限范围"`
	User        string `json:"user,omitempty" dc:"用户标识"`
}

// =================================================================
// 用户注册登录接口
// =================================================================

// RegisterReq 用户注册请求
type RegisterReq struct {
	g.Meta    `method:"post" path:"/auth/user/register" summary:"用户注册" tags:"认证授权"`
	Username  string `json:"username" dc:"用户名" v:"required|length:3,20"`
	Password  string `json:"password" dc:"密码" v:"required|length:6,20"`
	Email     string `json:"email" dc:"邮箱" v:"required|email"`
	Phone     string `json:"phone" dc:"手机号" v:"required|phone"`
	EmailCode string `json:"emailCode" dc:"邮箱验证码"`
	SmsCode   string `json:"smsCode" dc:"短信验证码"`
}

// RegisterRes 用户注册响应
type RegisterRes struct {
	g.Meta    `mime:"application/json"`
	UserId    uint64    `json:"userId" dc:"用户ID"`
	Username  string    `json:"username" dc:"用户名"`
	Email     string    `json:"email" dc:"邮箱"`
	CreatedAt time.Time `json:"createdAt" dc:"创建时间"`
}

// LoginReq 用户登录请求
type LoginReq struct {
	g.Meta    `method:"post" path:"/auth/user/login" summary:"用户登录" tags:"认证授权"`
	Username  string `json:"username" dc:"用户名"`
	Email     string `json:"email" dc:"邮箱"`
	Phone     string `json:"phone" dc:"手机号"`
	Password  string `json:"password" dc:"密码" v:"required"`
	LoginType string `json:"loginType" dc:"登录类型: username/email/phone" v:"required|in:username,email,phone"`
	EmailCode string `json:"emailCode" dc:"邮箱验证码"`
	SmsCode   string `json:"smsCode" dc:"短信验证码"`
}

// LoginRes 用户登录响应
type LoginRes struct {
	g.Meta      `mime:"application/json"`
	AccessToken string    `json:"accessToken" dc:"访问令牌"`
	TokenType   string    `json:"tokenType" dc:"令牌类型"`
	ExpiresIn   int64     `json:"expiresIn" dc:"过期时间（秒）"`
	User        *UserInfo `json:"user" dc:"用户信息"`
}

// UserInfo 用户信息
type UserInfo struct {
	UserId   uint64            `json:"userId" dc:"用户ID"`
	Username string            `json:"username" dc:"用户名"`
	Email    string            `json:"email" dc:"邮箱"`
	Phone    string            `json:"phone" dc:"手机号"`
	Status   consts.UserStatus `json:"status" dc:"用户状态:10=激活,20=禁用"`
}

// GetProfileReq 获取用户资料请求
type GetProfileReq struct {
	g.Meta `method:"get" path:"/auth/user/profile" summary:"获取用户资料" tags:"认证授权"`
}

// GetProfileRes 获取用户资料响应
type GetProfileRes struct {
	g.Meta `mime:"application/json"`
	UserInfo
}

// =================================================================
// 错误响应
// =================================================================

// ErrorRes 错误响应
type ErrorRes struct {
	g.Meta           `mime:"application/json" type:"application/json"`
	Error            string `json:"error" dc:"错误码"`
	ErrorDescription string `json:"errorDescription,omitempty" dc:"错误描述"`
}
