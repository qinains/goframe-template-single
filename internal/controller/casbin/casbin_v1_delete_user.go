package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// DeleteUser 删除用户请求
func (c *ControllerV1) DeleteUser(ctx context.Context, req *v1.DeleteUserReq) (res *v1.DeleteUserRes, err error) {
	// 调用服务层删除用户
	err = service.Auth().DeleteUser(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	return &v1.DeleteUserRes{}, nil
}
