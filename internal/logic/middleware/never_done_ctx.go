package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

// NeverDoneCtx 设置请求的Context为NeverDoneCtx，忽略客户端的取消请求并继续往下执行
func (s *sMiddleware) NeverDoneCtx(r *ghttp.Request) {
	r.SetCtx(r.GetNeverDoneCtx())
	r.Middleware.Next()
}
