// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package i18n

import (
	"context"

	"goframe-template-single/api/i18n/v1"
)

type II18NV1 interface {
	GetTranslation(ctx context.Context, req *v1.GetTranslationReq) (res *v1.GetTranslationRes, err error)
	GetLanguage(ctx context.Context, req *v1.GetLanguageReq) (res *v1.GetLanguageRes, err error)
	TestI18n(ctx context.Context, req *v1.TestI18nReq) (res *v1.TestI18nRes, err error)
	CreateOrUpdateTranslation(ctx context.Context, req *v1.CreateOrUpdateTranslationReq) (res *v1.CreateOrUpdateTranslationRes, err error)
	DeleteTranslation(ctx context.Context, req *v1.DeleteTranslationReq) (res *v1.DeleteTranslationRes, err error)
	GetTranslationList(ctx context.Context, req *v1.GetTranslationListReq) (res *v1.GetTranslationListRes, err error)
	ImportTranslations(ctx context.Context, req *v1.ImportTranslationsReq) (res *v1.ImportTranslationsRes, err error)
	ClearTranslationCache(ctx context.Context, req *v1.ClearTranslationCacheReq) (res *v1.ClearTranslationCacheRes, err error)
	TestPlaceholder(ctx context.Context, req *v1.TestPlaceholderReq) (res *v1.TestPlaceholderRes, err error)
}
