package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// CreateRole 创建角色请求
func (c *ControllerV1) CreateRole(ctx context.Context, req *v1.CreateRoleReq) (res *v1.CreateRoleRes, err error) {
	// 调用服务层创建角色
	role, err := service.Auth().CreateRole(ctx, req.Name, req.Code, req.Description)
	if err != nil {
		return nil, err
	}

	return &v1.CreateRoleRes{
		RoleId: uint64(role.Id),
	}, nil
}
