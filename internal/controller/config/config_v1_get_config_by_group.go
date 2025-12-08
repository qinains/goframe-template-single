package config

import (
	"context"

	v1 "goframe-template-single/api/config/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// GetConfigByGroup 根据组获取配置请求
func (c *ControllerV1) GetConfigByGroup(ctx context.Context, req *v1.GetConfigByGroupReq) (res *v1.GetConfigByGroupRes, err error) {
	result, err := service.Config().GetConfigByGroup(ctx, &model.GetConfigByGroupInput{
		Group: req.Group,
	})
	if err != nil {
		return nil, err
	}

	return &v1.GetConfigByGroupRes{
		Group:   result.Group,
		Configs: result.Configs,
	}, nil
}
