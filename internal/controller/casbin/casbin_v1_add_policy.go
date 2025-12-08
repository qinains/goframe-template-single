package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// AddPolicy 添加策略请求
func (c *ControllerV1) AddPolicy(ctx context.Context, req *v1.AddPolicyReq) (res *v1.AddPolicyRes, err error) {
	// 调用服务层添加策略
	err = service.Auth().AddPolicy(ctx, req.RoleCode, req.Resource, req.Action)
	if err != nil {
		return nil, err
	}

	return &v1.AddPolicyRes{}, nil
}
