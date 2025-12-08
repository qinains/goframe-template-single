package auth

import (
	"context"

	v1 "goframe-template-single/api/auth/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

func (c *ControllerV1) Token(ctx context.Context, req *v1.TokenReq) (res *v1.TokenRes, err error) {
	// 构造Logic层输入参数
	input := &model.TokenInput{
		GrantType:    req.GrantType,
		ClientId:     req.ClientId,
		ClientSecret: req.ClientSecret,
		User:         req.User,
		Scope:        req.Scope,
	}

	// 调用Logic层处理业务逻辑
	output, err := service.Auth().Token(ctx, input)
	if err != nil {
		return nil, err
	}

	// 构造API响应
	res = &v1.TokenRes{
		AccessToken: output.AccessToken,
		TokenType:   output.TokenType,
		ExpiresIn:   output.ExpiresIn,
		Scope:       output.Scope,
		User:        output.User,
	}

	return res, nil
}
