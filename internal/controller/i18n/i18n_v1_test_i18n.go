package i18n

import (
	"context"

	v1 "goframe-template-single/api/i18n/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/service"
	"goframe-template-single/internal/utility/response"

	"github.com/gogf/gf/v2/frame/g"
)

// TestI18n 测试i18n功能
func (c *ControllerV1) TestI18n(ctx context.Context, req *v1.TestI18nReq) (res *v1.TestI18nRes, err error) {
	r := g.RequestFromCtx(ctx)

	switch req.Type {
	case "success":
		response.Success(r, service.I18N().T(ctx, "common.success"), map[string]any{
			"message": service.I18N().T(ctx, "auth.loginSuccess"),
		})
	case "error":
		response.HandleError(r, errcode.New(ctx, errcode.CommonInternalServerError))
	case "notFound":
		response.HandleError(r, errcode.New(ctx, errcode.CommonNotFound))
	case "permissionDenied":
		response.HandleError(r, errcode.New(ctx, errcode.CommonPermissionDenied))
	default:
		response.Error(r, "Unknown test type")
	}

	return nil, nil
}
