// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package config

import (
	"context"

	"goframe-template-single/api/config/v1"
)

type IConfigV1 interface {
	GetConfig(ctx context.Context, req *v1.GetConfigReq) (res *v1.GetConfigRes, err error)
	GetConfigByGroup(ctx context.Context, req *v1.GetConfigByGroupReq) (res *v1.GetConfigByGroupRes, err error)
	SetConfig(ctx context.Context, req *v1.SetConfigReq) (res *v1.SetConfigRes, err error)
	DeleteConfig(ctx context.Context, req *v1.DeleteConfigReq) (res *v1.DeleteConfigRes, err error)
	ClearConfigCache(ctx context.Context, req *v1.ClearConfigCacheReq) (res *v1.ClearConfigCacheRes, err error)
}
