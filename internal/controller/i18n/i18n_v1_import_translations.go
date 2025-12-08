package i18n

import (
	"context"

	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
	"goframe-template-single/internal/utility/response"

	"github.com/gogf/gf/v2/frame/g"
)

// ImportTranslations 批量导入翻译
func (c *ControllerV1) ImportTranslations(ctx context.Context, req *v1.ImportTranslationsReq) (res *v1.ImportTranslationsRes, err error) {
	// 转换API请求到model结构体
	data := make([]model.TranslationInput, 0)
	for key, value := range req.Translations {
		data = append(data, model.TranslationInput{
			Language: req.Language,
			Module:   req.Module,
			Key:      key,
			Value:    value,
		})
	}

	// 调用service层处理导入逻辑
	res, err = service.I18N().ImportTranslations(ctx, &model.TranslationImportInput{
		Language: req.Language,
		Module:   req.Module,
		Data:     data,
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
	response.Success(r, "翻译数据导入完成", res)
	return res, nil
}
