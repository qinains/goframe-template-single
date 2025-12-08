package model

import (
	"goframe-template-single/internal/consts"
	"time"
)

// OAuth2相关模型
// TokenInput OAuth2令牌请求输入结构
type TokenInput struct {
	// 授权相关参数
	GrantType    string // 授权类型，固定值: client_credentials
	ClientId     string // 客户端标识符
	ClientSecret string // 客户端密钥
	User         string // 用户标识，可选
	Scope        string // 请求的权限范围，多个用空格分隔
}

// TokenOutput OAuth2令牌响应输出结构
type TokenOutput struct {
	AccessToken string `json:"accessToken"`     // 访问令牌
	TokenType   string `json:"tokenType"`       // 令牌类型，固定值: bearer
	ExpiresIn   int64  `json:"expiresIn"`       // 过期时间（秒）
	Scope       string `json:"scope,omitempty"` // 权限范围
	User        string `json:"user,omitempty"`  // 用户标识
}

// 用户相关模型
// RegisterInput 用户注册输入结构
type RegisterInput struct {
	Username  string `json:"username"`  // 用户名
	Password  string `json:"password"`  // 密码
	Email     string `json:"email"`     // 邮箱
	Phone     string `json:"phone"`     // 手机号
	EmailCode string `json:"emailCode"` // 邮箱验证码
	SmsCode   string `json:"smsCode"`   // 短信验证码
}

// RegisterOutput 用户注册输出结构
type RegisterOutput struct {
	UserId    uint64    `json:"userId"`    // 用户ID
	Username  string    `json:"username"`  // 用户名
	Email     string    `json:"email"`     // 邮箱
	CreatedAt time.Time `json:"createdAt"` // 创建时间
}

// LoginInput 用户登录输入结构
type LoginInput struct {
	Username  string `json:"username"`  // 用户名
	Email     string `json:"email"`     // 邮箱
	Phone     string `json:"phone"`     // 手机号
	Password  string `json:"password"`  // 密码
	LoginType string `json:"loginType"` // 登录类型: username/email/phone
	EmailCode string `json:"emailCode"` // 邮箱验证码
	SmsCode   string `json:"smsCode"`   // 短信验证码
}

// LoginOutput 用户登录输出结构
type LoginOutput struct {
	AccessToken string    `json:"accessToken"` // 访问令牌
	TokenType   string    `json:"tokenType"`   // 令牌类型
	ExpiresIn   int64     `json:"expiresIn"`   // 过期时间（秒）
	User        *UserInfo `json:"user"`        // 用户信息
}

// UserInfo 用户信息
type UserInfo struct {
	UserId   uint64            `json:"userId"`   // 用户ID
	Username string            `json:"username"` // 用户名
	Email    string            `json:"email"`    // 邮箱
	Phone    string            `json:"phone"`    // 手机号
	Status   consts.UserStatus `json:"status"`   // 用户状态
}

// GetProfileInput 获取用户资料输入结构
type GetProfileInput struct {
	UserId uint64 `json:"userId"` // 用户ID
}

// GetProfileOutput 获取用户资料输出结构
type GetProfileOutput struct {
	UserId   uint64            `json:"userId"`   // 用户ID
	Username string            `json:"username"` // 用户名
	Email    string            `json:"email"`    // 邮箱
	Phone    string            `json:"phone"`    // 手机号
	Status   consts.UserStatus `json:"status"`   // 用户状态
}
