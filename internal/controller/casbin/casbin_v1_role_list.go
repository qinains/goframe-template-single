package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/service"
)

// RoleList 获取角色列表请求
func (c *ControllerV1) RoleList(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error) {
	// 调用服务层获取角色列表
	roles, err := service.Auth().GetRoleList(ctx)
	if err != nil {
		return nil, err
	}

	// 转换角色信息
	roleInfos := make([]*v1.RoleInfo, 0, len(roles))
	for _, role := range roles {
		roleInfos = append(roleInfos, &v1.RoleInfo{
			Id:          uint64(role.Id),
			Name:        role.Name,
			Code:        role.Code,
			Description: role.Description,
			Status:      consts.RoleStatus(role.Status),
		})
	}

	return &v1.RoleListRes{
		List: roleInfos,
	}, nil
}
