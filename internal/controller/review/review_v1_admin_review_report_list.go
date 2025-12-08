package review

import (
	"context"

	v1 "goframe-template-single/api/review/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// AdminReviewReportList 管理员获取举报列表请求
func (c *ControllerV1) AdminReviewReportList(ctx context.Context, req *v1.AdminReviewReportListReq) (res *v1.AdminReviewReportListRes, err error) {
	// 获取当前管理员ID
	adminId := service.Middleware().GetUserId(ctx)
	if adminId == 0 {
		return nil, errcode.New(ctx, errcode.AdminNotLoggedIn)
	}

	// 调用服务层
	result, err := service.Review().AdminReviewReportList(ctx, &model.AdminReviewReportListInput{
		Page:   req.Page,
		Size:   req.Size,
		Status: req.Status,
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 转换数据类型
	list := make([]*v1.AdminReviewReportItemRes, 0, len(result.List))
	for _, item := range result.List {
		list = append(list, &v1.AdminReviewReportItemRes{
			Id:            item.Id,
			ReviewId:      item.ReviewId,
			ReviewTitle:   item.ReviewTitle,
			ReviewContent: item.ReviewContent,
			UserId:        item.UserId,
			UserName:      item.UserName,
			Reason:        item.Reason,
			Description:   item.Description,
			Status:        item.Status,
			AdminNote:     item.AdminNote,
		})
	}

	return &v1.AdminReviewReportListRes{
		List:  list,
		Total: result.Total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}
