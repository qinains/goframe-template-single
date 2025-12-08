package i18n

import (
	"context"

	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
	"goframe-template-single/internal/utility/response"

	"github.com/gogf/gf/v2/frame/g"
)

// CreateOrUpdateTranslation 创建或更新翻译
func (c *ControllerV1) CreateOrUpdateTranslation(ctx context.Context, req *v1.CreateOrUpdateTranslationReq) (res *v1.CreateOrUpdateTranslationRes, err error) {
	// 调用service层处理创建或更新逻辑
	res, err = service.I18N().CreateOrUpdateTranslation(ctx, &model.TranslationInput{
		Language:    req.Language,
		Module:      req.Module,
		Key:         req.Key,
		Value:       req.Value,
		Description: req.Description,
	})
	if err != nil {
		return res, err
	}

	// 清理相关缓存
	_, err = service.I18N().ClearTranslationCache(ctx, &model.TranslationCacheInput{
		Language: req.Language,
		Module:   req.Module,
	})
	if err != nil {
		g.Log().Errorf(ctx, "清理翻译缓存失败: %v", err)
	}

	r := g.RequestFromCtx(ctx)
	response.Success(r, "翻译数据保存成功", res)
	return res, nil
}
