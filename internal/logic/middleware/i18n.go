package middleware

import (
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/net/ghttp"
)

// I18n 国际化中间件实现
func (s *sMiddleware) I18n(r *ghttp.Request) {
	ctx := r.Context()

	// 从请求获取语言
	language := service.I18N().GetLanguageFromRequest(r)
	// 将语言设置到上下文
	ctx = service.I18N().SetLanguage(ctx, language)

	// 更新请求上下文
	r.SetCtx(ctx)

	// 继续处理请求
	r.Middleware.Next()
}
