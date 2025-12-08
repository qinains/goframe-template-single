package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/service"
)

// PermissionList 获取权限列表请求
func (c *ControllerV1) PermissionList(ctx context.Context, req *v1.PermissionListReq) (res *v1.PermissionListRes, err error) {
	// 调用服务层获取权限列表
	permissions, err := service.Auth().GetPermissionList(ctx)
	if err != nil {
		return nil, err
	}

	// 转换权限信息
	permissionInfos := make([]*v1.PermissionInfo, 0, len(permissions))
	for _, permission := range permissions {
		permissionInfos = append(permissionInfos, &v1.PermissionInfo{
			Id:        uint64(permission.Id),
			Name:      permission.Name,
			Code:      permission.Code,
			Type:      permission.Type,
			Path:      permission.Path,
			Method:    permission.Method,
			ParentId:  uint64(permission.ParentId),
			SortOrder: int(permission.SortOrder),
			Status:    consts.PermissionStatus(permission.Status),
		})
	}

	return &v1.PermissionListRes{
		List: permissionInfos,
	}, nil
}
