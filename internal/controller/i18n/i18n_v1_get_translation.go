package i18n

import (
	"context"

	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/service"
)

// GetTranslation 获取翻译文本
func (c *ControllerV1) GetTranslation(ctx context.Context, req *v1.GetTranslationReq) (res *v1.GetTranslationRes, err error) {
	// 如果指定了语言，临时设置语言
	currentCtx := ctx
	if req.Language != "" {
		currentCtx = service.I18N().SetLanguage(ctx, req.Language)
	}

	// 获取翻译
	translated := req.Key
	if len(req.Params) > 0 {
		translated = service.I18N().Tf(currentCtx, req.Key, req.Params...)
	} else {
		translated = service.I18N().T(currentCtx, req.Key)
	}

	return &v1.GetTranslationRes{
		Original:   req.Key,
		Translated: translated,
		Language:   service.I18N().GetLanguage(currentCtx),
	}, nil
}
