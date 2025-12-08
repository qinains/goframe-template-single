package i18n

import (
	"context"

	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
	"goframe-template-single/internal/utility/response"

	"github.com/gogf/gf/v2/frame/g"
)

// GetTranslationList 获取翻译列表
func (c *ControllerV1) GetTranslationList(ctx context.Context, req *v1.GetTranslationListReq) (res *v1.GetTranslationListRes, err error) {
	// 调用service层处理查询逻辑
	res, err = service.I18N().GetTranslationList(ctx, &model.TranslationListInput{
		Language: req.Language,
		Module:   req.Module,
		Key:      req.Key,
		Page:     req.Page,
		Size:     req.Size,
	})
	if err != nil {
		return res, err
	}

	r := g.RequestFromCtx(ctx)
	response.Success(r, "获取翻译列表成功", res)
	return res, nil
}
