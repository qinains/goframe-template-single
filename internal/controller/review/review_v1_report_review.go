package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// ReportReview 举报评价请求
func (c *ControllerV1) ReportReview(ctx context.Context, req *v1.ReportReviewReq) (res *v1.ReportReviewRes, err error) {
	// 获取当前用户ID
	userId := service.Middleware().GetUserId(ctx)
	if userId == 0 {
		return nil, errcode.New(ctx, errcode.UserNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().ReportReview(ctx, &model.ReportReviewInput{
		ReviewId:    req.Id,
		UserId:      userId,
		Reason:      req.Reason,
		Description: req.Description,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	return &v1.ReportReviewRes{
		ReportId: result.ReportId,
		Message:  result.Message,
	}, nil
}
