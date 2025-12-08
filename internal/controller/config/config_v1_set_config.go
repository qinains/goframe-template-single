package config

import (
	"context"

	v1 "goframe-template-single/api/config/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// SetConfig 设置配置请求
func (c *ControllerV1) SetConfig(ctx context.Context, req *v1.SetConfigReq) (res *v1.SetConfigRes, err error) {
	result, err := service.Config().SetConfig(ctx, &model.SetConfigInput{
		Key:   req.Key,
		Value: req.Value,
	})
	if err != nil {
		return nil, err
	}

	return &v1.SetConfigRes{
		Success: result.Success,
		Key:     result.Key,
		Value:   result.Value,
	}, nil
}
