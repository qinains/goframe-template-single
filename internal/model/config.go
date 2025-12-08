package model

// 配置相关模型

// GetConfigInput 获取配置输入结构
type GetConfigInput struct {
	// 配置键名，支持通配符 *
	Key     string `json:"key"`     // 配置键名
	Default string `json:"default"` // 默认值
}

// GetConfigOutput 获取配置输出结构
type GetConfigOutput struct {
	Key   string `json:"key"`   // 配置键名
	Value string `json:"value"` // 配置值
}

// SetConfigInput 设置配置输入结构
type SetConfigInput struct {
	Key   string `json:"key"`   // 配置键名
	Value string `json:"value"` // 配置值
}

// SetConfigOutput 设置配置输出结构
type SetConfigOutput struct {
	Success bool   `json:"success"` // 是否成功
	Key     string `json:"key"`     // 配置键名
	Value   string `json:"value"`   // 配置值
}

// DeleteConfigInput 删除配置输入结构
type DeleteConfigInput struct {
	Key string `json:"key"` // 配置键名
}

// DeleteConfigOutput 删除配置输出结构
type DeleteConfigOutput struct {
	Success bool   `json:"success"` // 是否成功
	Key     string `json:"key"`     // 删除的配置键名
}

// GetConfigByGroupInput 根据组获取配置输入结构
type GetConfigByGroupInput struct {
	Group string `json:"group"` // 配置组名
}

// GetConfigByGroupOutput 根据组获取配置输出结构
type GetConfigByGroupOutput struct {
	Group   string            `json:"group"`   // 配置组名
	Configs map[string]string `json:"configs"` // 配置键值对
}

// ClearConfigCacheInput 清除配置缓存输入结构
type ClearConfigCacheInput struct {
	// 可选：指定要清除的配置键，为空则清除所有配置缓存
	Key string `json:"key"`
	// 可选：指定要清除的配置组，为空则清除所有配置缓存
	Group string `json:"group"`
}

// ClearConfigCacheOutput 清除配置缓存输出结构
type ClearConfigCacheOutput struct {
	Success bool   `json:"success"` // 是否成功
	Message string `json:"message"` // 操作结果信息
}
