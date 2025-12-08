package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// AdminProcessReport 管理员处理举报请求
func (c *ControllerV1) AdminProcessReport(ctx context.Context, req *v1.AdminProcessReportReq) (res *v1.AdminProcessReportRes, err error) {
	// 获取当前管理员ID
	adminId := service.Middleware().GetUserId(ctx)
	if adminId == 0 {
		return nil, errcode.New(ctx, errcode.AdminNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().AdminProcessReport(ctx, &model.AdminProcessReportInput{
		Id:          req.Id,
		Status:      req.Status,
		AdminNote:   req.AdminNote,
		Action:      req.Action,
		ProcessedBy: adminId,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &v1.AdminProcessReportRes{
		Success: result.Success,
	}, nil
}
