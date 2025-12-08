package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// RemovePolicy 删除策略请求
func (c *ControllerV1) RemovePolicy(ctx context.Context, req *v1.RemovePolicyReq) (res *v1.RemovePolicyRes, err error) {
	// 调用服务层删除策略
	err = service.Auth().RemovePolicy(ctx, req.RoleCode, req.Resource, req.Action)
	if err != nil {
		return nil, err
	}

	return &v1.RemovePolicyRes{}, nil
}
