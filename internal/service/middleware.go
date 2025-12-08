// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	IMiddleware interface {
		// Casbin 权限中间件实现
		Casbin(r *ghttp.Request)
		// Common 通用请求处理，添加requestAt、处理头部信息等
		Common(r *ghttp.Request)
		// CORS 跨域中间件
		CORS(r *ghttp.Request)
		// I18n 国际化中间件实现
		I18n(r *ghttp.Request)
		// NeverDoneCtx 设置请求的Context为NeverDoneCtx，忽略客户端的取消请求并继续往下执行
		NeverDoneCtx(r *ghttp.Request)
		// Response is the default middleware handling handler response object and its error.
		Response(r *ghttp.Request)
		// Signature API签名验证中间件
		Signature(r *ghttp.Request)
		// Token JWT Token验证中间件
		Token(r *ghttp.Request)
		// GetUserId 获取用户信息
		GetUserId(ctx context.Context) uint64
		// GetClientId 获取客户端信息
		GetClientId(ctx context.Context) string
	}
)

var (
	localMiddleware IMiddleware
)

func Middleware() IMiddleware {
	if localMiddleware == nil {
		panic("implement not found for interface IMiddleware, forgot register?")
	}
	return localMiddleware
}

func RegisterMiddleware(i IMiddleware) {
	localMiddleware = i
}
