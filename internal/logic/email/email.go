package email

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"net/smtp"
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
	// 验证码缓存键前缀
	verificationCodeCachePrefix = "email_verification_code:"
	// 频率限制缓存键前缀
	emailRateLimitCachePrefix = "email_rate_limit:"
	// 验证失败次数缓存键前缀
	emailFailCountCachePrefix = "email_fail_count:"
)

// sEmail 邮箱服务实现
type sEmail struct{}

// New 创建邮箱服务实例
func New() *sEmail {
	return &sEmail{}
}

func init() {
	service.RegisterEmail(New())
}

// SendVerificationCode 发送邮箱验证码
func (s *sEmail) SendVerificationCode(ctx context.Context, email, purpose string) error {
	// 检查是否需要发送验证码
	needSend, err := s.NeedSendEmailCode(ctx)
	if err != nil {
		return errcode.New(ctx, errcode.EmailCheckConfigFailed, err)
	}
	if !needSend {
		// 如果不需要发送验证码，直接返回成功
		g.Log().Infof(ctx, "邮箱验证码功能已禁用，跳过发送验证码到: %s", email)
		return nil
	}

	// 安全防护检查
	if err := s.checkSecurityLimits(ctx, email, purpose); err != nil {
		return err
	}

	// 生成安全的验证码
	code, err := s.generateSecureVerificationCode(ctx)
	if err != nil {
		return errcode.New(ctx, errcode.EmailTemplateRenderFailed, err)
	}

	// 缓存验证码
	cacheKey := s.getCacheKey(email, purpose)
	expiry, err := s.getVerificationCodeExpiry(ctx)
	if err != nil {
		return errcode.New(ctx, errcode.EmailGetConfigFailed, err)
	}

	if err = gcache.Set(ctx, cacheKey, code, time.Duration(expiry)*time.Minute); err != nil {
		return errcode.New(ctx, errcode.EmailTemplateRenderFailed, err)
	}

	// 记录发送时间用于频率限制
	s.recordSendTime(ctx, email, purpose)

	// 发送邮件
	subject, body, err := s.getEmailContent(ctx, purpose, code, expiry)
	if err != nil {
		// 发送失败，删除缓存
		_, _ = gcache.Remove(ctx, cacheKey)
		return errcode.New(ctx, errcode.EmailTemplateRenderFailed, err)
	}

	err = s.sendEmail(ctx, email, subject, body)
	if err != nil {
		// 发送失败，删除缓存
		_, _ = gcache.Remove(ctx, cacheKey)
		return errcode.New(ctx, errcode.EmailSendFailed, err)
	}

	g.Log().Infof(ctx, "验证码发送成功，邮箱: %s, 用途: %s", email, purpose)
	return nil
}

// VerifyCode 验证邮箱验证码
func (s *sEmail) VerifyCode(ctx context.Context, email, code, purpose string) error {
	// 检查是否需要验证码
	needSend, err := s.NeedSendEmailCode(ctx)
	if err != nil {
		return errcode.New(ctx, errcode.EmailCheckConfigFailed, err)
	}
	if !needSend {
		// 如果不需要验证码，直接返回成功
		return nil
	}

	cacheKey := s.getCacheKey(email, purpose)
	cachedCode, err := gcache.Get(ctx, cacheKey)
	if err != nil {
		return errcode.New(ctx, errcode.EmailTemplateRenderFailed, err)
	}

	if cachedCode == nil {
		// 验证码不存在，增加失败次数
		s.increaseFailCount(ctx, email, purpose)
		return errcode.New(ctx, errcode.EmailVerificationCodeExpired)
	}

	if cachedCode.String() != code {
		// 验证码错误，增加失败次数
		s.increaseFailCount(ctx, email, purpose)
		return errcode.New(ctx, errcode.EmailVerificationCodeInvalid)
	}

	// 验证成功，删除缓存和失败次数记录
	_, _ = gcache.Remove(ctx, cacheKey)
	s.clearFailCount(ctx, email, purpose)
	return nil
}

// NeedSendEmailCode 检查是否需要发送验证码
func (s *sEmail) NeedSendEmailCode(ctx context.Context) (bool, error) {
	result, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     consts.ConfigKeyNeedSendEmailCode,
		Default: "false",
	})
	if err != nil {
		return false, errcode.New(ctx, errcode.EmailCheckConfigFailed, err)
	}

	return gconv.Bool(result.Value), nil
}

// GetEmailConfig 获取邮箱配置
func (s *sEmail) GetEmailConfig(ctx context.Context) (map[string]any, error) {
	result, err := service.Config().GetConfigByGroup(ctx, &model.GetConfigByGroupInput{
		Group: "email",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.EmailGetConfigFailed, err)
	}

	// 转换为map[string]interface{}格式
	config := make(map[string]any)
	for key, value := range result.Configs {
		config[key] = value
	}

	return config, nil
}

// generateSecureVerificationCode 生成安全的验证码
func (s *sEmail) generateSecureVerificationCode(ctx context.Context) (string, error) {
	length, err := s.getVerificationCodeLength(ctx)
	if err != nil {
		return "", err
	}

	// 生成纯数字验证码
	rand.Seed(time.Now().UnixNano())
	code := ""
	for range length {
		code += string(rune('0' + rand.Intn(10)))
	}

	return code, nil
}

// getVerificationCodeExpiry 获取验证码过期时间（分钟）
func (s *sEmail) getVerificationCodeExpiry(ctx context.Context) (int, error) {
	return s.getIntConfig(ctx, consts.ConfigKeyVerificationCodeExpiry, 5) // 默认5分钟
}

// getVerificationCodeLength 获取验证码长度
func (s *sEmail) getVerificationCodeLength(ctx context.Context) (int, error) {
	return s.getIntConfig(ctx, consts.ConfigKeyVerificationCodeLength, 6) // 默认6位
}

// getIntConfig 获取整数类型的配置
func (s *sEmail) getIntConfig(ctx context.Context, key string, defaultValue int) (int, error) {
	result, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     key,
		Default: strconv.Itoa(defaultValue),
	})
	if err != nil {
		return defaultValue, errcode.New(ctx, errcode.EmailGetConfigFailed, err)
	}

	return gconv.Int(result.Value), nil
}

// getCacheKey 获取缓存键
func (s *sEmail) getCacheKey(email, purpose string) string {
	return fmt.Sprintf("%s%s_%s", verificationCodeCachePrefix, email, purpose)
}

// getSubject 获取邮件主题
func (s *sEmail) getSubject(purpose string) string {
	switch purpose {
	case "register":
		return "注册验证码"
	case "login":
		return "登录验证码"
	case "resetPassword":
		return "重置密码验证码"
	default:
		return "验证码"
	}
}

// getBody 获取邮件内容
func (s *sEmail) getBody(code, purpose string) string {
	switch purpose {
	case "register":
		return fmt.Sprintf("您正在进行注册操作，验证码为：%s，请在5分钟内使用。如非本人操作，请忽略此邮件。", code)
	case "login":
		return fmt.Sprintf("您正在进行登录操作，验证码为：%s，请在5分钟内使用。如非本人操作，请忽略此邮件。", code)
	case "resetPassword":
		return fmt.Sprintf("您正在进行重置密码操作，验证码为：%s，请在5分钟内使用。如非本人操作，请忽略此邮件。", code)
	default:
		return fmt.Sprintf("您的验证码为：%s，请在5分钟内使用。", code)
	}
}

// sendEmail 发送邮件
func (s *sEmail) sendEmail(ctx context.Context, to, subject, body string) error {
	config, err := s.GetEmailConfig(ctx)
	if err != nil {
		return errcode.New(ctx, errcode.EmailGetConfigFailed, err)
	}

	// 检查是否有SendGrid配置
	sendgridApiKey := gconv.String(config[consts.ConfigKeySendgridApiKey])
	sendgridFromEmail := gconv.String(config[consts.ConfigKeySendgridFromEmail])
	sendgridFromName := gconv.String(config[consts.ConfigKeySendgridFromName])

	if sendgridApiKey != "" && sendgridFromEmail != "" {
		// 使用SendGrid发送邮件
		return s.sendEmailViaSendGrid(ctx, sendgridApiKey, sendgridFromEmail, sendgridFromName, to, subject, body)
	}

	// 使用SMTP发送邮件（原有逻辑）
	host := gconv.String(config[consts.ConfigKeySmtpHost])
	port := gconv.Int(config[consts.ConfigKeySmtpPort])
	username := gconv.String(config[consts.ConfigKeySmtpUsername])
	password := gconv.String(config[consts.ConfigKeySmtpPassword])

	if host == "" || port == 0 || username == "" || password == "" {
		return errcode.New(ctx, errcode.EmailConfigIncomplete)
	}

	// 构建邮件地址
	auth := smtp.PlainAuth("", username, password, host)
	addr := fmt.Sprintf("%s:%d", host, port)

	// 构建邮件内容
	msg := fmt.Sprintf("To: %s\r\nSubject: %s\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s", to, subject, body)

	// 发送邮件
	err = smtp.SendMail(addr, auth, username, []string{to}, []byte(msg))
	if err != nil {
		return errcode.New(ctx, errcode.EmailSendFailed, err)
	}

	return nil
}

// sendEmailViaSendGrid 通过SendGrid发送邮件
func (s *sEmail) sendEmailViaSendGrid(ctx context.Context, apiKey, fromEmail, fromName, to, subject, body string) error {
	// 这里使用简单的HTTP请求调用SendGrid API
	// 注意：在实际生产环境中，建议使用官方SendGrid Go SDK

	// 从配置服务获取SendGrid API地址
	var url string
	config := service.Config()
	result, err := config.GetConfig(ctx, &model.GetConfigInput{
		Key: consts.ConfigKeySendgridApiUrl,
	})
	if err != nil || result.Value == "" {
		url = "https://api.sendgrid.com/v3/mail/send" // 默认值
	} else {
		url = result.Value
	}

	// 构建邮件内容
	emailData := map[string]any{
		"personalizations": []map[string]any{
			{
				"to": []map[string]any{
					{
						"email": to,
					},
				},
			},
		},
		"from": map[string]any{
			"email": fromEmail,
			"name":  fromName,
		},
		"subject": subject,
		"content": []map[string]any{
			{
				"type":  "text/html",
				"value": body,
			},
		},
	}

	// 发送HTTP请求
	client := g.Client()
	response, err := client.SetHeader("Authorization", "Bearer "+apiKey).
		SetHeader("Content-Type", "application/json").
		Post(ctx, url, emailData)

	if err != nil {
		return errcode.New(ctx, errcode.EmailSendFailed, err)
	}

	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusAccepted {
		return errcode.New(ctx, errcode.EmailSendFailed)
	}

	return nil
}

// checkSecurityLimits 检查安全限制
func (s *sEmail) checkSecurityLimits(ctx context.Context, email, purpose string) error {
	// 1. 检查发送频率限制（同一邮箱1分钟内最多发送1次）
	if err := s.checkSendRateLimit(ctx, email, purpose); err != nil {
		return err
	}

	// 2. 检查失败次数限制（同一邮箱1小时内验证失败超过5次则临时禁用）
	if err := s.checkFailCountLimit(ctx, email, purpose); err != nil {
		return err
	}

	return nil
}

// checkSendRateLimit 检查发送频率限制
func (s *sEmail) checkSendRateLimit(ctx context.Context, email, purpose string) error {
	rateLimitKey := fmt.Sprintf("%s%s_%s", emailRateLimitCachePrefix, email, purpose)

	// 检查最近发送时间
	lastSendAt, err := gcache.Get(ctx, rateLimitKey)
	if err != nil {
		return errcode.New(ctx, errcode.EmailSendTooFrequently, err)
	}

	if lastSendAt != nil {
		// 1分钟内不能重复发送
		if time.Since(lastSendAt.Time()) < time.Minute {
			return errcode.New(ctx, errcode.EmailSendTooFrequently)
		}
	}

	return nil
}

// recordSendTime 记录发送时间
func (s *sEmail) recordSendTime(ctx context.Context, email, purpose string) {
	rateLimitKey := fmt.Sprintf("%s%s_%s", emailRateLimitCachePrefix, email, purpose)
	_ = gcache.Set(ctx, rateLimitKey, time.Now(), 2*time.Minute) // 保存2分钟用于检查
}

// checkFailCountLimit 检查失败次数限制
func (s *sEmail) checkFailCountLimit(ctx context.Context, email, purpose string) error {
	failCountKey := fmt.Sprintf("%s%s_%s", emailFailCountCachePrefix, email, purpose)

	failCount, err := gcache.Get(ctx, failCountKey)
	if err != nil {
		return errcode.New(ctx, errcode.EmailTooManyFailures, err)
	}

	if failCount != nil {
		count := gconv.Int(failCount.String())
		if count >= 5 {
			return errcode.New(ctx, errcode.EmailTooManyFailures)
		}
	}

	return nil
}

// increaseFailCount 增加失败次数
func (s *sEmail) increaseFailCount(ctx context.Context, email, purpose string) {
	failCountKey := fmt.Sprintf("%s%s_%s", emailFailCountCachePrefix, email, purpose)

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
		g.Log().Warningf(ctx, "邮箱 %s 验证失败次数过多，临时禁用", email)
	}
}

// clearFailCount 清除失败次数
func (s *sEmail) clearFailCount(ctx context.Context, email, purpose string) {
	failCountKey := fmt.Sprintf("%s%s_%s", emailFailCountCachePrefix, email, purpose)
	_, _ = gcache.Remove(ctx, failCountKey)
}

// getEmailContent 获取邮件内容（支持多语言模板）
func (s *sEmail) getEmailContent(ctx context.Context, purpose, code string, expiry int) (subject, body string, err error) {
	// 获取当前语言
	locale := service.I18N().GetLanguage(ctx)

	// 尝试从i18n表获取模板
	templateKey := "email." + purpose + ".subject"
	subject = s.getI18nContent(ctx, locale, templateKey)
	if subject == "" {
		subject = s.getSubject(purpose) // 使用默认主题
	}

	templateKey = "email." + purpose + ".body"
	bodyTemplate := s.getI18nContent(ctx, locale, templateKey)
	if bodyTemplate == "" {
		bodyTemplate = s.getBody(code, purpose) // 使用默认内容
	} else {
		// 使用模板渲染内容
		body, err = s.renderTemplate(ctx, bodyTemplate, map[string]any{
			"Code":    code,
			"Expiry":  expiry,
			"Purpose": purpose,
		})
		if err != nil {
			return "", "", errcode.New(ctx, errcode.EmailTemplateRenderFailed, err)
		}
		return subject, body, nil
	}

	// 渲染默认模板
	body, err = s.renderTemplate(ctx, bodyTemplate, map[string]any{
		"Code":    code,
		"Expiry":  expiry,
		"Purpose": purpose,
	})
	if err != nil {
		// 如果模板渲染失败，使用原始内容
		body = bodyTemplate
	}

	return subject, body, nil
}

// getI18nContent 从i18n表获取内容
func (s *sEmail) getI18nContent(ctx context.Context, locale, key string) string {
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
func (s *sEmail) renderTemplate(ctx context.Context, tmplStr string, data any) (string, error) {
	if tmplStr == "" {
		return "", nil
	}

	tmpl, err := template.New("content").Parse(tmplStr)
	if err != nil {
		return "", errcode.New(ctx, errcode.EmailTemplateRenderFailed, err)
	}

	var buf strings.Builder
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return "", errcode.New(ctx, errcode.EmailTemplateRenderFailed, err)
	}

	return buf.String(), nil
}
