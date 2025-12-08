// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/model"

	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	II18N interface {
		// T 翻译文本
		T(ctx context.Context, key string, args ...any) string
		// TModule 翻译文本,携带模块查询
		TModule(ctx context.Context, module string, key string, args ...any) string
		// Tf 翻译文本（格式化）
		Tf(ctx context.Context, key string, params ...any) string
		// SetLanguage 设置语言
		SetLanguage(ctx context.Context, language string) context.Context
		// GetLanguage 从上下文获取语言
		GetLanguage(ctx context.Context) string
		// GetLanguageFromRequest 从HTTP请求获取语言
		GetLanguageFromRequest(r *ghttp.Request) string
		// GetTranslation 从指定模块获取翻译
		GetTranslation(ctx context.Context, language string, key string, module string) string
		// CreateOrUpdateTranslation 创建或更新翻译
		CreateOrUpdateTranslation(ctx context.Context, in *model.TranslationInput) (res *v1.CreateOrUpdateTranslationRes, err error)
		// DeleteTranslation 删除翻译
		DeleteTranslation(ctx context.Context, in *model.TranslationDeleteInput) (res *v1.DeleteTranslationRes, err error)
		// GetTranslationList 获取翻译列表
		GetTranslationList(ctx context.Context, in *model.TranslationListInput) (res *v1.GetTranslationListRes, err error)
		// ImportTranslations 批量导入翻译
		ImportTranslations(ctx context.Context, in *model.TranslationImportInput) (res *v1.ImportTranslationsRes, err error)
		// ClearTranslationCache 清理翻译缓存
		ClearTranslationCache(ctx context.Context, in *model.TranslationCacheInput) (res *v1.ClearTranslationCacheRes, err error)
	}
)

var (
	localI18N II18N
)

func I18N() II18N {
	if localI18N == nil {
		panic("implement not found for interface II18N, forgot register?")
	}
	return localI18N
}

func RegisterI18N(i II18N) {
	localI18N = i
}
