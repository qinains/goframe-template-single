package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	// ClearAllCacheReq 清理所有缓存请求
	ClearAllCacheReq struct {
		g.Meta `method:"delete" path:"/cache/clear-all" summary:"清理所有缓存" tags:"缓存管理"`
	}

	// ClearAllCacheRes 清理所有缓存响应
	ClearAllCacheRes struct {
		Message string `json:"message" dc:"操作结果消息"`
	}
)
