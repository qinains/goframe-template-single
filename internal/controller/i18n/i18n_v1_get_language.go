package i18n

import (
	"context"

	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/service"
)

// GetLanguage 获取当前语言
func (c *ControllerV1) GetLanguage(ctx context.Context, req *v1.GetLanguageReq) (res *v1.GetLanguageRes, err error) {
	return &v1.GetLanguageRes{
		Language: service.I18N().GetLanguage(ctx),
		Defaults: []string{"zh-CN", "en"},
	}, nil
}
