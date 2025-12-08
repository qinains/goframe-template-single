package model

// CasbinConfig Casbin配置结构
type CasbinConfig struct {
	EnableLog   bool   `json:"enableLog" dc:"是否启用日志"`
	ModelConfig string `json:"modelConfig" dc:"Casbin模型配置"`
}
