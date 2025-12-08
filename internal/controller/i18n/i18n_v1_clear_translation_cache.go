package i18n

import (
	"context"

	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
	"goframe-template-single/internal/utility/response"

	"github.com/gogf/gf/v2/frame/g"
)

// ClearTranslationCache 清理翻译缓存
func (c *ControllerV1) ClearTranslationCache(ctx context.Context, req *v1.ClearTranslationCacheReq) (res *v1.ClearTranslationCacheRes, err error) {
	// 调用service层处理缓存清理逻辑
	res, err = service.I18N().ClearTranslationCache(ctx, &model.TranslationCacheInput{
		Language: req.Language,
		Module:   req.Module,
	})
	if err != nil {
		return res, err
	}

	r := g.RequestFromCtx(ctx)
	response.Success(r, "翻译缓存清理完成", res)
	return res, nil
}
