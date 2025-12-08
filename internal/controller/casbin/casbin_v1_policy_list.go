package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/service"
)

// PolicyList 获取策略列表请求
func (c *ControllerV1) PolicyList(ctx context.Context, req *v1.PolicyListReq) (res *v1.PolicyListRes, err error) {
	// 调用服务层获取所有策略
	policies := service.Auth().GetPolicies(ctx)

	return &v1.PolicyListRes{
		List: policies,
	}, nil
}
