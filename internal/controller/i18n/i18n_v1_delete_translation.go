package i18n

import (
	"context"

	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
	"goframe-template-single/internal/utility/response"

	"github.com/gogf/gf/v2/frame/g"
)

// DeleteTranslation 删除翻译
func (c *ControllerV1) DeleteTranslation(ctx context.Context, req *v1.DeleteTranslationReq) (res *v1.DeleteTranslationRes, err error) {
	// 调用service层处理删除逻辑
	res, err = service.I18N().DeleteTranslation(ctx, &model.TranslationDeleteInput{
		Id: uint64(req.Id),
	})
	if err != nil {
		return res, err
	}

	r := g.RequestFromCtx(ctx)
	response.Success(r, "翻译数据删除成功", res)
	return res, nil
}
