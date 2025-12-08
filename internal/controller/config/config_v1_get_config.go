package config

import (
	"context"

	v1 "goframe-template-single/api/config/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// GetConfig 获取配置请求
func (c *ControllerV1) GetConfig(ctx context.Context, req *v1.GetConfigReq) (res *v1.GetConfigRes, err error) {
	// 调用配置服务
	result, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     req.Key,
		Default: req.Default,
	})
	if err != nil {
		return nil, err
	}

	return &v1.GetConfigRes{
		Key:   result.Key,
		Value: result.Value,
	}, nil
}
