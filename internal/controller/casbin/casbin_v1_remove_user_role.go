package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// RemoveUserRole 移除用户角色请求
func (c *ControllerV1) RemoveUserRole(ctx context.Context, req *v1.RemoveUserRoleReq) (res *v1.RemoveUserRoleRes, err error) {
	// 调用服务层移除用户的角色
	err = service.Auth().RemoveRoleForUser(ctx, req.UserId, req.RoleCode)
	if err != nil {
		return nil, err
	}

	return &v1.RemoveUserRoleRes{}, nil
}
