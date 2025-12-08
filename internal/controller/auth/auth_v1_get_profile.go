package auth

import (
	"context"

	v1 "goframe-template-single/api/auth/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) GetProfile(ctx context.Context, req *v1.GetProfileReq) (res *v1.GetProfileRes, err error) {
	userId := service.Middleware().GetUserId(ctx)

	// 构造Logic层输入参数
	input := &model.GetProfileInput{
		UserId: userId,
	}

	// 调用Logic层处理业务逻辑
	output, err := service.Auth().GetProfile(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构造API响应
	res = &v1.GetProfileRes{
		UserInfo: v1.UserInfo{
			UserId:   output.UserId,
			Username: output.Username,
			Email:    output.Email,
			Phone:    output.Phone,
			Status:   output.Status,
		},
	}

	return res, nil
}
