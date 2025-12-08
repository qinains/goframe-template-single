package sms

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/util/gconv"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"
)

const (
	// 短信验证码缓存键前缀
	smsVerificationCodeCachePrefix = "sms_verification_code:"
	// 频率限制缓存键前缀
	smsRateLimitCachePrefix = "sms_rate_limit:"
	// 验证失败次数缓存键前缀
	smsFailCountCachePrefix = "sms_fail_count:"
)

// sSms 短信服务实现
type sSms struct{}

// New 创建短信服务实例
func New() *sSms {
	return &sSms{}
}

func init() {
	service.RegisterSms(New())
}

// ISmsProvider 短信服务提供商接口
type ISmsProvider interface {
	SendSms(ctx context.Context, phone, code, purpose string) error
	SendSmsWithContent(ctx context.Context, phone, content string) error
}

// DefaultSmsProvider 默认短信提供商实现
type DefaultSmsProvider struct{}

func (p *DefaultSmsProvider) SendSms(ctx context.Context, phone, code, purpose string) error {
	return nil
}

func (p *DefaultSmsProvider) SendSmsWithContent(ctx context.Context, phone, content string) error {
	return nil
}

// SendVerificationCode 发送短信验证码
func (s *sSms) SendVerificationCode(ctx context.Context, phone, purpose string) error {
	// 检查是否需要发送验证码
	needSend, err := s.NeedSendSmsCode(ctx)
	if err != nil {
		return errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}
	if !needSend {
		// 如果不需要发送验证码，直接返回成功
		g.Log().Infof(ctx, "短信验证码功能已禁用，跳过发送验证码到: %s", phone)
		return nil
	}

	// 安全防护检查
	if err := s.checkSecurityLimits(ctx, phone, purpose); err != nil {
		return err
	}

	// 生成验证码
	code, err := s.generateSecureVerificationCode(ctx)
	if err != nil {
		return errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	// 缓存验证码
	cacheKey := s.getCacheKey(phone, purpose)
	expiry, err := s.getSmsCodeExpiry(ctx)
	if err != nil {
		return errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	if err = gcache.Set(ctx, cacheKey, code, time.Duration(expiry)*time.Minute); err != nil {
		return errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	// 记录发送时间用于频率限制
	s.recordSendTime(ctx, phone, purpose)

	// 获取短信服务提供商
	provider, err := s.getSmsProvider(ctx)
	if err != nil {
		_, _ = gcache.Remove(ctx, cacheKey) // 发送失败，删除缓存
		return errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	// 获取短信内容
	content, err := s.getSmsContent(ctx, purpose, code, expiry)
	if err != nil {
		_, _ = gcache.Remove(ctx, cacheKey) // 发送失败，删除缓存
		return errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	// 发送短信，将内容传递给provider
	err = provider.SendSmsWithContent(ctx, phone, content)
	if err != nil {
		_, _ = gcache.Remove(ctx, cacheKey) // 发送失败，删除缓存
		return errcode.New(ctx, errcode.SmsSendFailed, err)
	}

	g.Log().Infof(ctx, "短信发送成功，手机号: %s, 内容: %s", phone, content)

	g.Log().Infof(ctx, "短信验证码发送成功，手机号: %s, 用途: %s", phone, purpose)
	return nil
}

// VerifyCode 验证短信验证码
func (s *sSms) VerifyCode(ctx context.Context, phone, code, purpose string) error {
	// 检查是否需要验证码
	needSend, err := s.NeedSendSmsCode(ctx)
	if err != nil {
		return errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}
	if !needSend {
		// 如果不需要验证码，直接返回成功
		return nil
	}

	cacheKey := s.getCacheKey(phone, purpose)
	cachedCode, err := gcache.Get(ctx, cacheKey)
	if err != nil {
		return errcode.New(ctx, errcode.SmsVerificationCodeExpired, err)
	}

	if cachedCode == nil {
		// 验证码不存在，增加失败次数
		s.increaseFailCount(ctx, phone, purpose)
		return errcode.New(ctx, errcode.SmsVerificationCodeExpired)
	}

	if cachedCode.String() != code {
		// 验证码错误，增加失败次数
		s.increaseFailCount(ctx, phone, purpose)
		return errcode.New(ctx, errcode.SmsVerificationCodeInvalid)
	}

	// 验证成功，删除缓存和失败次数记录
	_, _ = gcache.Remove(ctx, cacheKey)
	s.clearFailCount(ctx, phone, purpose)
	return nil
}

// NeedSendSmsCode 检查是否需要发送短信验证码
func (s *sSms) NeedSendSmsCode(ctx context.Context) (bool, error) {
	result, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     consts.ConfigKeyNeedSendSmsCode,
		Default: "false",
	})
	if err != nil {
		return false, errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	return gconv.Bool(result.Value), nil
}

// getSmsProvider 获取短信服务提供商
func (s *sSms) getSmsProvider(ctx context.Context) (ISmsProvider, error) {
	// 简化实现 - 返回一个默认的provider
	return &DefaultSmsProvider{}, nil
}

// getSmsProviderName 获取短信服务提供商名称
func (s *sSms) getSmsProviderName(ctx context.Context) (string, error) {
	// 在获取提供商配置前，先清除sms组的配置缓存以确保获取最新配置
	_, err := service.Config().ClearConfigCache(ctx, &model.ClearConfigCacheInput{
		Group: "sms",
	})
	if err != nil {
		g.Log().Warningf(ctx, "清除SMS配置缓存失败: %v", err)
	}

	return s.getStringConfig(ctx, consts.ConfigKeySmsProvider, string(consts.SmsProviderAliyun))
}

// getSmsCodeExpiry 获取验证码过期时间（分钟）
func (s *sSms) getSmsCodeExpiry(ctx context.Context) (int, error) {
	return s.getIntConfig(ctx, consts.ConfigKeySmsCodeExpiry, 5) // 默认5分钟
}

// getSmsCodeLength 获取验证码长度
func (s *sSms) getSmsCodeLength(ctx context.Context) (int, error) {
	return s.getIntConfig(ctx, consts.ConfigKeySmsCodeLength, 6) // 默认6位
}

// GetSmsConfig 获取短信配置
func (s *sSms) GetSmsConfig(ctx context.Context) (map[string]any, error) {
	result, err := service.Config().GetConfigByGroup(ctx, &model.GetConfigByGroupInput{
		Group: "sms",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	// 转换为map[string]interface{}格式
	config := make(map[string]any)
	for key, value := range result.Configs {
		config[key] = value
	}

	return config, nil
}

// getStringConfig 获取字符串类型的配置
func (s *sSms) getStringConfig(ctx context.Context, key string, defaultValue string) (string, error) {
	result, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     key,
		Default: defaultValue,
	})
	if err != nil {
		return defaultValue, errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	return result.Value, nil
}

// getIntConfig 获取整数类型的配置
func (s *sSms) getIntConfig(ctx context.Context, key string, defaultValue int) (int, error) {
	result, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     key,
		Default: strconv.Itoa(defaultValue),
	})
	if err != nil {
		return defaultValue, errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	return gconv.Int(result.Value), nil
}

// generateSecureVerificationCode 生成安全的验证码
func (s *sSms) generateSecureVerificationCode(ctx context.Context) (string, error) {
	length, err := s.getSmsCodeLength(ctx)
	if err != nil {
		return "", err
	}

	// 生成纯数字验证码
	rand.New(rand.NewSource(time.Now().UnixNano()))
	code := ""
	for range length {
		code += string(rune('0' + rand.Intn(10)))
	}

	return code, nil
}

// getCacheKey 获取缓存键
func (s *sSms) getCacheKey(phone, purpose string) string {
	return fmt.Sprintf("%s%s_%s", smsVerificationCodeCachePrefix, phone, purpose)
}

// checkSecurityLimits 检查安全限制
func (s *sSms) checkSecurityLimits(ctx context.Context, phone, purpose string) error {
	// 1. 检查发送频率限制（同一手机号1分钟内最多发送1次）
	if err := s.checkSendRateLimit(ctx, phone, purpose); err != nil {
		return err
	}

	// 2. 检查失败次数限制（同一手机号1小时内验证失败超过5次则临时禁用）
	if err := s.checkFailCountLimit(ctx, phone, purpose); err != nil {
		return err
	}

	return nil
}

// checkSendRateLimit 检查发送频率限制
func (s *sSms) checkSendRateLimit(ctx context.Context, phone, purpose string) error {
	rateLimitKey := fmt.Sprintf("%s%s_%s", smsRateLimitCachePrefix, phone, purpose)

	// 检查最近发送时间
	lastSendAt, err := gcache.Get(ctx, rateLimitKey)
	if err != nil {
		return errcode.New(ctx, errcode.SmsSendTooFrequently, err)
	}

	if lastSendAt != nil {
		// 1分钟内不能重复发送
		if time.Since(lastSendAt.Time()) < time.Minute {
			return errcode.New(ctx, errcode.SmsSendTooFrequently)
		}
	}

	return nil
}

// recordSendTime 记录发送时间
func (s *sSms) recordSendTime(ctx context.Context, phone, purpose string) {
	rateLimitKey := fmt.Sprintf("%s%s_%s", smsRateLimitCachePrefix, phone, purpose)
	_ = gcache.Set(ctx, rateLimitKey, time.Now(), 2*time.Minute) // 保存2分钟用于检查
}

// checkFailCountLimit 检查失败次数限制
func (s *sSms) checkFailCountLimit(ctx context.Context, phone, purpose string) error {
	failCountKey := fmt.Sprintf("%s%s_%s", smsFailCountCachePrefix, phone, purpose)

	failCount, err := gcache.Get(ctx, failCountKey)
	if err != nil {
		return errcode.New(ctx, errcode.SmsTooManyFailures, err)
	}

	if failCount != nil {
		count := gconv.Int(failCount.String())
		if count >= 5 {
			return errcode.New(ctx, errcode.SmsTooManyFailures)
		}
	}

	return nil
}

// increaseFailCount 增加失败次数
func (s *sSms) increaseFailCount(ctx context.Context, phone, purpose string) {
	failCountKey := fmt.Sprintf("%s%s_%s", smsFailCountCachePrefix, phone, purpose)

	var currentCount int
	count, err := gcache.Get(ctx, failCountKey)
	if err == nil && count != nil {
		currentCount = gconv.Int(count.String())
	}

	currentCount++
	// 失败次数保存1小时
	_ = gcache.Set(ctx, failCountKey, currentCount, time.Hour)

	// 如果失败次数过多，触发临时禁用
	if currentCount >= 5 {
		g.Log().Warningf(ctx, "手机号 %s 验证失败次数过多，临时禁用", phone)
	}
}

// clearFailCount 清除失败次数
func (s *sSms) clearFailCount(ctx context.Context, phone, purpose string) {
	failCountKey := fmt.Sprintf("%s%s_%s", smsFailCountCachePrefix, phone, purpose)
	_, _ = gcache.Remove(ctx, failCountKey)
}

// getSmsContent 获取短信内容（支持多语言模板）
func (s *sSms) getSmsContent(ctx context.Context, purpose, code string, expiry int) (string, error) {
	// 获取当前语言
	locale := service.I18N().GetLanguage(ctx)

	// 尝试从i18n表获取模板
	templateKey := "sms." + purpose + ".body"
	bodyTemplate := s.getI18nContent(ctx, locale, templateKey)
	if bodyTemplate == "" {
		// 使用默认内容
		switch purpose {
		case "register":
			return fmt.Sprintf("【您的应用名】您正在进行注册操作，验证码为：%s，请在%d分钟内使用。如非本人操作，请忽略此短信。", code, expiry), nil
		case "login":
			return fmt.Sprintf("【您的应用名】您正在进行登录操作，验证码为：%s，请在%d分钟内使用。如非本人操作，请忽略此短信。", code, expiry), nil
		case "resetPassword":
			return fmt.Sprintf("【您的应用名】您正在进行重置密码操作，验证码为：%s，请在%d分钟内使用。如非本人操作，请忽略此短信。", code, expiry), nil
		default:
			return fmt.Sprintf("【您的应用名】您的验证码为：%s，请在%d分钟内使用。", code, expiry), nil
		}
	}

	// 使用模板渲染内容
	body, err := s.renderTemplate(ctx, bodyTemplate, map[string]any{
		"Code":    code,
		"Expiry":  expiry,
		"Purpose": purpose,
	})
	if err != nil {
		return "", errcode.New(ctx, errcode.SmsConfigIncomplete, err)
	}

	return body, nil
}

// getI18nContent 从i18n表获取内容
func (s *sSms) getI18nContent(ctx context.Context, locale, key string) string {
	var i18nEntity *entity.I18N
	err := dao.I18N.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     "i18n_content_" + locale + "_" + key,
			Duration: 30 * time.Minute, // 缓存30分钟
		}).
		Where(dao.I18N.Columns().Language, locale).
		Where(dao.I18N.Columns().Key, key).
		Where(dao.I18N.Columns().Status, consts.I18NStatusEnabled).
		Scan(&i18nEntity)
	if err != nil || i18nEntity == nil {
		return ""
	}

	return i18nEntity.Value
}

// renderTemplate 渲染模板
func (s *sSms) renderTemplate(ctx context.Context, tmplStr string, data any) (string, error) {
	if tmplStr == "" {
		return "", nil
	}

	tmpl, err := template.New("content").Parse(tmplStr)
	if err != nil {
		return "", errcode.New(ctx, errcode.SmsSendFailed, err)
	}

	var buf strings.Builder
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return "", errcode.New(ctx, errcode.SmsSendFailed, err)
	}

	return buf.String(), nil
}
