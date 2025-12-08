package auth

import (
	"context"

	v1 "goframe-template-single/api/auth/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error) {
	// 构造Logic层输入参数
	input := &model.RegisterInput{
		Username:  req.Username,
		Password:  req.Password,
		Email:     req.Email,
		Phone:     req.Phone,
		EmailCode: req.EmailCode,
		SmsCode:   req.SmsCode,
	}

	// 调用Logic层处理业务逻辑
	output, err := service.Auth().Register(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构造API响应
	res = &v1.RegisterRes{
		UserId:    output.UserId,
		Username:  output.Username,
		Email:     output.Email,
		CreatedAt: output.CreatedAt,
	}

	return res, nil
}
