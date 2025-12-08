package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// UpdateRole 更新角色请求
func (c *ControllerV1) UpdateRole(ctx context.Context, req *v1.UpdateRoleReq) (res *v1.UpdateRoleRes, err error) {
	// 调用服务层更新角色
	err = service.Auth().UpdateRole(ctx, req.RoleId, req.Name, req.Code, req.Description)
	if err != nil {
		return nil, err
	}

	return &v1.UpdateRoleRes{}, nil
}
