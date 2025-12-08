package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// UpdateUser 更新用户请求
func (c *ControllerV1) UpdateUser(ctx context.Context, req *v1.UpdateUserReq) (res *v1.UpdateUserRes, err error) {
	// 调用服务层更新用户
	err = service.Auth().UpdateUser(ctx, req.UserId, req.Username, req.Email, req.Phone, req.RoleIds)
	if err != nil {
		return nil, err
	}

	return &v1.UpdateUserRes{}, nil
}
