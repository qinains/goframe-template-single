package middleware

import (
	"goframe-template-single/internal/service"
)

// sMiddleware is the struct for implementing all middleware interfaces.
type sMiddleware struct{}

func init() {
	// 注册中间件服务
	service.RegisterMiddleware(New())
}

func New() *sMiddleware {
	return &sMiddleware{}
}
