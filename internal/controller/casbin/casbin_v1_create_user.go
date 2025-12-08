package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// CreateUser 创建用户请求
func (c *ControllerV1) CreateUser(ctx context.Context, req *v1.CreateUserReq) (res *v1.CreateUserRes, err error) {
	// 调用服务层创建用户
	user, err := service.Auth().CreateUser(ctx, req.Username, req.Password, req.Email, req.Phone, req.RoleIds)
	if err != nil {
		return nil, err
	}

	return &v1.CreateUserRes{
		UserId: uint64(user.Id),
	}, nil
}
