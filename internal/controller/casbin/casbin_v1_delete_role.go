package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// DeleteRole 删除角色请求
func (c *ControllerV1) DeleteRole(ctx context.Context, req *v1.DeleteRoleReq) (res *v1.DeleteRoleRes, err error) {
	// 调用服务层删除角色
	err = service.Auth().DeleteRole(ctx, req.RoleId)
	if err != nil {
		return nil, err
	}

	return &v1.DeleteRoleRes{}, nil
}
