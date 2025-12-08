package config

import (
	"context"

	v1 "goframe-template-single/api/config/v1"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
)

// ClearConfigCache 清除配置缓存请求
func (c *ControllerV1) ClearConfigCache(ctx context.Context, req *v1.ClearConfigCacheReq) (res *v1.ClearConfigCacheRes, err error) {
	result, err := service.Config().ClearConfigCache(ctx, &model.ClearConfigCacheInput{
		Key:   req.Key,
		Group: req.Group,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ClearConfigCacheRes{
		Success: result.Success,
		Message: result.Message,
	}, nil
}
