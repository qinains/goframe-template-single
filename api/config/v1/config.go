package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	// GetConfigReq 获取配置请求
	GetConfigReq struct {
		g.Meta  `method:"get" path:"/config" summary:"获取单个配置"`
		Key     string `json:"key" dc:"配置键名" v:"required"`
		Default string `json:"default" dc:"默认值，当配置不存在时返回"`
	}

	// GetConfigRes 获取配置响应
	GetConfigRes struct {
		Key   string `json:"key" dc:"配置键名"`
		Value string `json:"value" dc:"配置值"`
	}

	// GetConfigByGroupReq 根据组获取配置请求
	GetConfigByGroupReq struct {
		g.Meta `method:"get" path:"/config/group" summary:"根据组获取配置"`
		Group  string `json:"group" dc:"配置组名" v:"required"`
	}

	// GetConfigByGroupRes 根据组获取配置响应
	GetConfigByGroupRes struct {
		Group   string            `json:"group" dc:"配置组名"`
		Configs map[string]string `json:"configs" dc:"配置键值对"`
	}

	// SetConfigReq 设置配置请求
	SetConfigReq struct {
		g.Meta `method:"post" path:"/config" summary:"设置配置"`
		Key    string `json:"key" dc:"配置键名" v:"required"`
		Value  string `json:"value" dc:"配置值" v:"required"`
	}

	// SetConfigRes 设置配置响应
	SetConfigRes struct {
		Success bool   `json:"success" dc:"是否成功"`
		Key     string `json:"key" dc:"配置键名"`
		Value   string `json:"value" dc:"配置值"`
	}

	// DeleteConfigReq 删除配置请求
	DeleteConfigReq struct {
		g.Meta `method:"delete" path:"/config" summary:"删除配置"`
		Key    string `json:"key" dc:"配置键名" v:"required"`
	}

	// DeleteConfigRes 删除配置响应
	DeleteConfigRes struct {
		Success bool   `json:"success" dc:"是否成功"`
		Key     string `json:"key" dc:"删除的配置键名"`
	}

	// ClearConfigCacheReq 清除配置缓存请求
	ClearConfigCacheReq struct {
		g.Meta `method:"delete" path:"/config/cache" summary:"清除配置缓存"`
		Key    string `json:"key" dc:"配置键名，为空则清除所有配置缓存"`
		Group  string `json:"group" dc:"配置组名，为空则清除所有配置缓存"`
	}

	// ClearConfigCacheRes 清除配置缓存响应
	ClearConfigCacheRes struct {
		Success bool   `json:"success" dc:"是否成功"`
		Message string `json:"message" dc:"操作结果信息"`
	}
)
