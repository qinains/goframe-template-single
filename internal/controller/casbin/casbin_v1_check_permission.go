package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// CheckPermission 检查权限请求
func (c *ControllerV1) CheckPermission(ctx context.Context, req *v1.CheckPermissionReq) (res *v1.CheckPermissionRes, err error) {
	// 调用服务层检查用户权限
	allowed, err := service.Auth().CheckPermission(ctx, req.UserId, req.Resource, req.Action)
	if err != nil {
		return nil, err
	}

	return &v1.CheckPermissionRes{
		Allowed: allowed,
	}, nil
}
