package auth

import (
	"context"

	v1 "goframe-template-single/api/auth/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	// 构造Logic层输入参数
	input := &model.LoginInput{
		Username:  req.Username,
		Email:     req.Email,
		Phone:     req.Phone,
		Password:  req.Password,
		LoginType: req.LoginType,
		EmailCode: req.EmailCode,
		SmsCode:   req.SmsCode,
	}

	// 调用Logic层处理业务逻辑
	output, err := service.Auth().Login(ctx, input)
	if err != nil {
		return nil, err
	}

	// 转换用户信息
	userInfo := &v1.UserInfo{
		UserId:   output.User.UserId,
		Username: output.User.Username,
		Email:    output.User.Email,
		Phone:    output.User.Phone,
		Status:   output.User.Status,
	}

	// 构造API响应
	res = &v1.LoginRes{
		AccessToken: output.AccessToken,
		TokenType:   output.TokenType,
		ExpiresIn:   output.ExpiresIn,
		User:        userInfo,
	}

	return res, nil
}
