package cache

import (
	"context"

	v1 "goframe-template-single/api/cache/v1"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/service"
)

// ClearAllCache 清理所有缓存请求
func (c *ControllerV1) ClearAllCache(ctx context.Context, req *v1.ClearAllCacheReq) (res *v1.ClearAllCacheRes, err error) {
	// 调用服务层清理所有缓存
	err = service.Cache().ClearAllCache(ctx)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 构建响应
	res = &v1.ClearAllCacheRes{
		Message: "所有缓存已清理完成",
	}

	return res, nil
}
