package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// AddUserRole 为用户添加角色请求
func (c *ControllerV1) AddUserRole(ctx context.Context, req *v1.AddUserRoleReq) (res *v1.AddUserRoleRes, err error) {
	// 调用服务层为用户添加角色
	err = service.Auth().AddRoleForUser(ctx, req.UserId, req.RoleCode)
	if err != nil {
		return nil, err
	}

	return &v1.AddUserRoleRes{}, nil
}
