package config

import (
	"context"

	v1 "goframe-template-single/api/config/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// DeleteConfig 删除配置请求
func (c *ControllerV1) DeleteConfig(ctx context.Context, req *v1.DeleteConfigReq) (res *v1.DeleteConfigRes, err error) {
	result, err := service.Config().DeleteConfig(ctx, &model.DeleteConfigInput{
		Key: req.Key,
	})
	if err != nil {
		return nil, err
	}

	return &v1.DeleteConfigRes{
		Success: result.Success,
		Key:     result.Key,
	}, nil
}
