// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package cache

import (
	"context"

	"goframe-template-single/api/cache/v1"
)

type ICacheV1 interface {
	ClearAllCache(ctx context.Context, req *v1.ClearAllCacheReq) (res *v1.ClearAllCacheRes, err error)
}
