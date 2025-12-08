package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// UserRoles 获取用户角色请求
func (c *ControllerV1) UserRoles(ctx context.Context, req *v1.UserRolesReq) (res *v1.UserRolesRes, err error) {
	// 调用服务层获取用户角色列表
	roles := service.Auth().GetUserRoles(ctx, req.UserId)

	return &v1.UserRolesRes{
		Roles: roles,
	}, nil
}
