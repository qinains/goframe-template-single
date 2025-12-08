package i18n

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/net/ghttp"
)

type sI18n struct {
	manager *gi18n.Manager
}

func New() *sI18n {
	manager := gi18n.New()
	// 设置i18n文件路径
	if err := manager.SetPath("manifest/i18n"); err != nil {
		panic(fmt.Errorf("设置i18n文件路径失败: %w", err))
	}

	return &sI18n{
		manager: manager,
	}
}

func init() {
	service.RegisterI18N(New())
}

// T 翻译文本
func (s *sI18n) T(ctx context.Context, key string, args ...any) string {
	language := s.GetLanguage(ctx)

	// 1. 尝试从文件系统获取翻译 - 使用gi18n.WithLanguage
	ctxWithLang := gi18n.WithLanguage(ctx, language)
	if translation := s.manager.T(ctxWithLang, key); translation != key {
		return s.processPlaceholders(translation, args...)
	}

	// 2. 尝试从数据库获取翻译
	if translation := s.GetTranslation(ctx, language, key, ""); translation != "" {
		return s.processPlaceholders(translation, args...)
	}

	// 3. 返回原始key，也处理占位符
	return s.processPlaceholders(key, args...)
}

// TModule 翻译文本,携带模块查询
func (s *sI18n) TModule(ctx context.Context, module, key string, args ...any) string {
	language := s.GetLanguage(ctx)

	// 1. 尝试从文件系统获取翻译 - 使用gi18n.WithLanguage
	ctxWithLang := gi18n.WithLanguage(ctx, language)
	if translation := s.manager.T(ctxWithLang, key); translation != key {
		return s.processPlaceholders(translation, args...)
	}

	// 2. 尝试从数据库获取翻译
	if translation := s.GetTranslation(ctx, language, key, module); translation != "" {
		return s.processPlaceholders(translation, args...)
	}

	// 3. 返回原始key，也处理占位符
	return s.processPlaceholders(key, args...)
}

// processPlaceholders 处理占位符替换
func (s *sI18n) processPlaceholders(text string, args ...any) string {
	if len(args) == 0 {
		return text
	}

	result := text

	// 检查是否包含{}格式的占位符
	hasBracePlaceholders := false
	for i := 0; i < len(args); i++ {
		// 检查从0开始的索引 {0}, {1}, {2}
		if strings.Contains(result, fmt.Sprintf("{%d}", i)) {
			hasBracePlaceholders = true
			break
		}
		// 检查从1开始的索引 {1}, {2}, {3}
		if strings.Contains(result, fmt.Sprintf("{%d}", i+1)) {
			hasBracePlaceholders = true
			break
		}
	}

	// 优先处理{}格式的占位符
	if hasBracePlaceholders {
		// 首先尝试从1开始的索引 {1}, {2}, {3}（更常见的格式）
		hasOneBasedPlaceholders := false
		for i := 0; i < len(args); i++ {
			placeholder := fmt.Sprintf("{%d}", i+1)
			if strings.Contains(result, placeholder) {
				hasOneBasedPlaceholders = true
				result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", args[i]))
			}
		}

		// 如果没有从1开始的占位符，再处理从0开始的 {0}, {1}, {2}
		if !hasOneBasedPlaceholders {
			for i, arg := range args {
				placeholder := fmt.Sprintf("{%d}", i)
				if strings.Contains(result, placeholder) {
					result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", arg))
				}
			}
		}
	} else {
		// 如果没有{}格式的占位符，尝试处理Go格式化占位符
		if strings.Contains(result, "%") {
			// 确保参数数量匹配
			placeholderCount := strings.Count(result, "%") - strings.Count(result, "%%")
			if placeholderCount == len(args) {
				result = fmt.Sprintf(result, args...)
			}
		}
	}

	return result
}

// Tf 翻译文本（格式化）
func (s *sI18n) Tf(ctx context.Context, key string, params ...any) string {
	return s.T(ctx, key, params...) // 目前使用相同的实现
}

// SetLanguage 设置语言
func (s *sI18n) SetLanguage(ctx context.Context, language string) context.Context {
	return context.WithValue(ctx, "lang", language)
}

// GetLanguage 从上下文获取语言
func (s *sI18n) GetLanguage(ctx context.Context) string {
	// 优先从上下文获取
	if language := ctx.Value("lang"); language != nil {
		if langStr, ok := language.(string); ok {
			return langStr
		}
	}

	// 从HTTP请求头获取
	if r := g.RequestFromCtx(ctx); r != nil {
		return s.GetLanguageFromRequest(r)
	}

	// 从配置获取默认语言
	return "zh-CN"
}

// GetLanguageFromRequest 从HTTP请求获取语言
func (s *sI18n) GetLanguageFromRequest(r *ghttp.Request) string {
	// 1. 优先从URL参数获取
	if lang := r.GetQuery("lang"); lang != nil && lang.String() != "" {
		return lang.String()
	}

	// 从自定义语言头获取
	if langHeader := r.Header.Get("X-Language"); langHeader != "" {
		return langHeader
	}

	// 从Accept-Language头获取
	if acceptLanguage := r.Header.Get("Accept-Language"); acceptLanguage != "" {
		return parseAcceptLanguage(acceptLanguage)
	}

	// 从Cookie获取
	if langCookie := r.Cookie.Get("lang"); langCookie != nil && langCookie.String() != "" {
		return langCookie.String()
	}
	// 返回默认语言
	return g.Cfg().MustGet(r.Context(), "i18n.default", "zh-CN").String()
}

// parseAcceptLanguage 解析Accept-Language头部，返回首选语言
// 优先选择带区域代码的语言，如 zh-CN, en-US
// 例如: "zh-CN,zh;q=0.9,en;q=0.8,en-GB;q=0.7,en-US;q=0.6" -> "zh-CN"
// 例如: "en-GB;q=0.8,en-US;q=0.9,en" -> "en-US" (优先选择带区域代码的)
func parseAcceptLanguage(acceptLanguage string) string {
	// 按逗号分割语言列表
	languages := strings.Split(acceptLanguage, ",")

	type languageCandidate struct {
		code      string
		weight    float64
		hasRegion bool
	}

	var candidates []languageCandidate
	re := regexp.MustCompile(`^\s*([a-zA-Z\-]+)(?:\s*;\s*q=([0-9.]+))?\s*$`)

	for _, lang := range languages {
		matches := re.FindStringSubmatch(strings.TrimSpace(lang))
		if len(matches) >= 2 {
			langCode := matches[1]
			q := 1.0 // 默认质量值

			// 如果有质量值，解析它
			if len(matches) >= 3 && matches[2] != "" {
				q = g.NewVar(matches[2]).Float64()
			}

			// 检查是否包含区域代码（如 en-US, zh-CN）
			hasRegion := strings.Contains(langCode, "-")

			candidates = append(candidates, languageCandidate{
				code:      langCode,
				weight:    q,
				hasRegion: hasRegion,
			})
		}
	}

	if len(candidates) == 0 {
		return ""
	}

	// 首先尝试找到带区域代码的候选项
	var bestWithRegion *languageCandidate
	var bestWithoutRegion *languageCandidate

	for i, candidate := range candidates {
		if candidate.hasRegion {
			if bestWithRegion == nil || candidate.weight > bestWithRegion.weight {
				bestWithRegion = &candidates[i]
			}
		} else {
			if bestWithoutRegion == nil || candidate.weight > bestWithoutRegion.weight {
				bestWithoutRegion = &candidates[i]
			}
		}
	}

	// 优先返回带区域代码的候选项
	if bestWithRegion != nil {
		return bestWithRegion.code
	}

	// 如果没有带区域代码的，返回最佳的基础语言
	if bestWithoutRegion != nil {
		return bestWithoutRegion.code
	}

	return ""
}

// GetTranslation 从指定模块获取翻译，没有进行文本格式化替换
func (s *sI18n) GetTranslation(ctx context.Context, language, key, module string) string {
	var translation *entity.I18N
	err := dao.I18N.Ctx(ctx).
		Where(dao.I18N.Columns().Language, language).
		Where(dao.I18N.Columns().Key, key).
		Where(dao.I18N.Columns().Status, consts.I18NStatusEnabled).
		Handler(func(m *gdb.Model) *gdb.Model {
			if module != "" {
				return m.Where(dao.I18N.Columns().Module, module)
			}
			return m
		}).
		Cache(gdb.CacheOption{
			Name:     fmt.Sprintf("translation:%s:%s:%s", language, module, key),
			Duration: 1 * time.Hour, // 1小时缓存
			Force:    false,
		}).
		Scan(&translation)

	if err != nil {
		g.Log().Warningf(ctx, "Failed to get translation from database (module: %s, key: %s): %v", module, key, err)
		return ""
	}

	if translation != nil {
		return translation.Value
	}

	return ""
}

// CreateOrUpdateTranslation 创建或更新翻译
func (s *sI18n) CreateOrUpdateTranslation(ctx context.Context, in *model.TranslationInput) (res *v1.CreateOrUpdateTranslationRes, err error) {
	// 检查是否已存在
	var existingTranslation *entity.I18N
	err = dao.I18N.Ctx(ctx).
		Where(dao.I18N.Columns().Language, in.Language).
		Where(dao.I18N.Columns().Module, in.Module).
		Where(dao.I18N.Columns().Key, in.Key).
		Scan(&existingTranslation)

	if err != nil {
		return nil, errcode.New(ctx, errcode.I18nTranslationNotFound, err)
	}

	if existingTranslation != nil {
		// 更新现有记录 - 使用链式调用，类型安全
		_, err = dao.I18N.Ctx(ctx).
			Data(dao.I18N.Columns().Language, in.Language).
			Data(dao.I18N.Columns().Module, in.Module).
			Data(dao.I18N.Columns().Key, in.Key).
			Data(dao.I18N.Columns().Value, in.Value).
			Data(dao.I18N.Columns().Description, in.Description).
			Data(dao.I18N.Columns().Status, consts.I18NStatusEnabled).
			Where(dao.I18N.Columns().Id, existingTranslation.Id).
			Update()
		if err != nil {
			return nil, errcode.New(ctx, errcode.I18nTranslationUpdateFailed, err)
		}
		res = &v1.CreateOrUpdateTranslationRes{Id: int(existingTranslation.Id)}
	} else {
		// 创建新记录 - 使用链式调用，类型安全
		result, err := dao.I18N.Ctx(ctx).
			Data(dao.I18N.Columns().Language, in.Language).
			Data(dao.I18N.Columns().Module, in.Module).
			Data(dao.I18N.Columns().Key, in.Key).
			Data(dao.I18N.Columns().Value, in.Value).
			Data(dao.I18N.Columns().Status, consts.I18NStatusEnabled).
			Insert()
		if err != nil {
			return nil, errcode.New(ctx, errcode.I18nTranslationCreateFailed, err)
		}
		id, _ := result.LastInsertId()
		res = &v1.CreateOrUpdateTranslationRes{Id: int(id)}
	}

	return res, nil
}

// DeleteTranslation 删除翻译
func (s *sI18n) DeleteTranslation(ctx context.Context, in *model.TranslationDeleteInput) (res *v1.DeleteTranslationRes, err error) {
	// 获取要删除的翻译信息
	var translation *entity.I18N
	err = dao.I18N.Ctx(ctx).Where(dao.I18N.Columns().Id, in.Id).Scan(&translation)
	if err != nil {
		return nil, errcode.New(ctx, errcode.I18nTranslationNotFound, err)
	}

	if translation == nil {
		return nil, errcode.New(ctx, errcode.I18nTranslationNotFound)
	}

	// 删除记录
	_, err = dao.I18N.Ctx(ctx).Where(dao.I18N.Columns().Id, in.Id).Delete()
	if err != nil {
		return nil, errcode.New(ctx, errcode.I18nTranslationDeleteFailed, err)
	}

	return &v1.DeleteTranslationRes{}, nil
}

// GetTranslationList 获取翻译列表
func (s *sI18n) GetTranslationList(ctx context.Context, in *model.TranslationListInput) (res *v1.GetTranslationListRes, err error) {
	query := dao.I18N.Ctx(ctx)

	// 添加查询条件
	if in.Language != "" {
		query = query.Where(dao.I18N.Columns().Language, in.Language)
	}
	if in.Module != "" {
		query = query.Where(dao.I18N.Columns().Module, in.Module)
	}
	if in.Key != "" {
		query = query.WhereLike(dao.I18N.Columns().Key, "%"+in.Key+"%")
	}

	// 计算总数
	total, err := query.Count()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 分页查询
	var translations []*entity.I18N
	page := in.Page
	if page <= 0 {
		page = 1
	}
	size := in.Size
	if size <= 0 {
		size = 10
	}
	err = query.Page(page, size).
		OrderDesc(dao.I18N.Columns().UpdatedAt).
		Scan(&translations)

	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换数据
	list := make([]v1.TranslationItem, 0, len(translations))
	for _, t := range translations {
		item := v1.TranslationItem{
			Id:          int(t.Id),
			Language:    t.Language,
			Module:      t.Module,
			Key:         t.Key,
			Value:       t.Value,
			Description: t.Description,
			Status:      int(t.Status),
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
		list = append(list, item)
	}

	res = &v1.GetTranslationListRes{
		List:  list,
		Page:  page,
		Size:  size,
		Total: int(total),
	}

	return res, nil
}

// ImportTranslations 批量导入翻译
func (s *sI18n) ImportTranslations(ctx context.Context, in *model.TranslationImportInput) (res *v1.ImportTranslationsRes, err error) {
	successCount := 0
	failedCount := 0

	for _, translation := range in.Data {
		// 检查是否已存在
		var existingTranslation *entity.I18N
		err = dao.I18N.Ctx(ctx).
			Where(dao.I18N.Columns().Language, translation.Language).
			Where(dao.I18N.Columns().Module, translation.Module).
			Where(dao.I18N.Columns().Key, translation.Key).
			Scan(&existingTranslation)

		if err != nil {
			g.Log().Errorf(ctx, "查询翻译数据失败: %v", err)
			failedCount++
			continue
		}

		// 创建或更新 - 使用链式调用，类型安全
		if existingTranslation != nil {
			_, err = dao.I18N.Ctx(ctx).
				Data(dao.I18N.Columns().Language, translation.Language).
				Data(dao.I18N.Columns().Module, translation.Module).
				Data(dao.I18N.Columns().Key, translation.Key).
				Data(dao.I18N.Columns().Value, translation.Value).
				Data(dao.I18N.Columns().Status, consts.I18NStatusEnabled).
				Where(dao.I18N.Columns().Id, existingTranslation.Id).
				Update()
		} else {
			_, err = dao.I18N.Ctx(ctx).
				Data(dao.I18N.Columns().Language, translation.Language).
				Data(dao.I18N.Columns().Module, translation.Module).
				Data(dao.I18N.Columns().Key, translation.Key).
				Data(dao.I18N.Columns().Value, translation.Value).
				Data(dao.I18N.Columns().Status, consts.I18NStatusEnabled).
				Insert()
		}

		if err != nil {
			g.Log().Errorf(ctx, "保存翻译数据失败: %v", err)
			failedCount++
		} else {
			successCount++
		}
	}

	res = &v1.ImportTranslationsRes{
		SuccessCount: successCount,
		FailedCount:  failedCount,
	}

	return res, nil
}

// ClearTranslationCache 清理翻译缓存
func (s *sI18n) ClearTranslationCache(ctx context.Context, in *model.TranslationCacheInput) (res *v1.ClearTranslationCacheRes, err error) {
	clearedCount := 0

	// 简化的缓存清理逻辑，实际项目中可以根据需要完善
	// 这里只是模拟清理过程
	if in.Language != "" && in.Module != "" {
		g.Log().Infof(ctx, "清理翻译缓存: language=%s, module=%s", in.Language, in.Module)
		clearedCount++
	} else if in.Language != "" {
		g.Log().Infof(ctx, "清理翻译缓存: language=%s", in.Language)
		clearedCount++
	}

	// 返回清理结果
	return &v1.ClearTranslationCacheRes{}, nil
}
