package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type (
	// 获取翻译请求
	GetTranslationReq struct {
		g.Meta   `method:"get" path:"/i18n/translate" summary:"获取翻译文本" tags:"国际化"`
		Key      string `json:"key" dc:"翻译键" v:"required"`
		Language string `json:"language" dc:"指定语言"`
		Params   []any  `json:"params" dc:"翻译参数"`
	}

	// 获取翻译响应
	GetTranslationRes struct {
		Original   string `json:"original" dc:"原始文本"`
		Translated string `json:"translated" dc:"翻译文本"`
		Language   string `json:"language" dc:"当前语言"`
	}

	// 获取当前语言请求
	GetLanguageReq struct {
		g.Meta `method:"get" path:"/i18n/language" summary:"获取当前语言" tags:"国际化"`
	}

	// 获取当前语言响应
	GetLanguageRes struct {
		Language string   `json:"language" dc:"当前语言"`
		Defaults []string `json:"defaults" dc:"支持的语言列表"`
	}

	// 测试i18n请求
	TestI18nReq struct {
		g.Meta `method:"post" path:"/i18n/test" summary:"测试i18n功能" tags:"国际化"`
		Type   string `json:"type" dc:"测试类型" v:"required|in:success,error,not_found,permission_denied"`
	}

	// 测试i18n响应
	TestI18nRes struct{}

	// 创建/更新翻译请求
	CreateOrUpdateTranslationReq struct {
		g.Meta      `method:"post" path:"/i18n/translation" summary:"创建或更新翻译" tags:"国际化管理"`
		Language    string `json:"language" dc:"语言代码" v:"required"`
		Module      string `json:"module" dc:"模块" v:"required"`
		Key         string `json:"key" dc:"翻译键" v:"required"`
		Value       string `json:"value" dc:"翻译值" v:"required"`
		Description string `json:"description" dc:"描述"`
	}

	// 创建/更新翻译响应
	CreateOrUpdateTranslationRes struct {
		Id int `json:"id" dc:"翻译ID"`
	}

	// 删除翻译请求
	DeleteTranslationReq struct {
		g.Meta `method:"delete" path:"/i18n/translation/{id}" summary:"删除翻译" tags:"国际化管理"`
		Id     int `path:"id" dc:"翻译ID" v:"required"`
	}

	// 删除翻译响应
	DeleteTranslationRes struct{}

	// 获取翻译列表请求
	GetTranslationListReq struct {
		g.Meta   `method:"get" path:"/i18n/translations" summary:"获取翻译列表" tags:"国际化管理"`
		Language string `json:"language" dc:"语言代码"`
		Module   string `json:"module" dc:"模块"`
		Key      string `json:"key" dc:"翻译键"`
		Status   int    `json:"status" dc:"状态"`
		Page     int    `json:"page" dc:"页码" v:"min:1|default:1"`
		Size     int    `json:"size" dc:"每页数量" v:"min:1|max:100|default:20"`
	}

	// 翻译项
	TranslationItem struct {
		Id          int       `json:"id" dc:"ID"`
		Language    string    `json:"language" dc:"语言代码"`
		Module      string    `json:"module" dc:"模块"`
		Key         string    `json:"key" dc:"翻译键"`
		Value       string    `json:"value" dc:"翻译值"`
		Description string    `json:"description" dc:"描述"`
		Status      int       `json:"status" dc:"状态"`
		CreatedAt   time.Time `json:"createdAt" dc:"创建时间"`
		UpdatedAt   time.Time `json:"updatedAt" dc:"更新时间"`
	}

	// 获取翻译列表响应
	GetTranslationListRes struct {
		List  []TranslationItem `json:"list" dc:"翻译列表"`
		Page  int               `json:"page" dc:"当前页码"`
		Size  int               `json:"size" dc:"每页数量"`
		Total int               `json:"total" dc:"总数"`
	}

	// 批量导入翻译请求
	ImportTranslationsReq struct {
		g.Meta       `method:"post" path:"/i18n/translations/import" summary:"批量导入翻译" tags:"国际化管理"`
		Language     string            `json:"language" dc:"语言代码" v:"required"`
		Module       string            `json:"module" dc:"模块" v:"required"`
		Translations map[string]string `json:"translations" dc:"翻译数据(key: value)"`
	}

	// 批量导入翻译响应
	ImportTranslationsRes struct {
		SuccessCount int `json:"successCount" dc:"成功数量"`
		FailedCount  int `json:"failedCount" dc:"失败数量"`
	}

	// 清理翻译缓存请求
	ClearTranslationCacheReq struct {
		g.Meta   `method:"delete" path:"/i18n/cache" summary:"清理翻译缓存" tags:"国际化管理"`
		Language string `json:"language" dc:"语言代码"`
		Module   string `json:"module" dc:"模块"`
	}

	// 清理翻译缓存响应
	ClearTranslationCacheRes struct{}

	// 测试占位符功能请求
	TestPlaceholderReq struct {
		g.Meta    `method:"get" path:"/i18n/test-placeholder" summary:"测试占位符功能" tags:"国际化测试"`
		TestError bool `json:"testError" dc:"是否测试错误"`
	}

	// 测试占位符功能响应
	TestPlaceholderRes struct {
		PlaceholderTests []g.Map `json:"placeholderTests" dc:"占位符测试结果"`
		ErrorTests       []g.Map `json:"errorTests" dc:"错误码测试结果"`
		Language         string  `json:"language" dc:"当前语言"`
	}
)
