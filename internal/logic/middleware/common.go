package middleware

import (
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
)

// Common 通用请求处理，添加requestAt、处理头部信息等
func (s *sMiddleware) Common(r *ghttp.Request) {
	r.SetCtxVar("requestAt", time.Now())
	r.Middleware.Next()
}
