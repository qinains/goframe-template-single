// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Config is the golang structure for table config.
type Config struct {
	Id          uint64    `json:"id"          orm:"id"          description:"配置ID"`           // 配置ID
	Group       string    `json:"group"       orm:"group"       description:"配置组"`            // 配置组
	Key         string    `json:"key"         orm:"key"         description:"配置键"`            // 配置键
	Description string    `json:"description" orm:"description" description:"配置描述"`           // 配置描述
	Value       string    `json:"value"       orm:"value"       description:"配置值"`            // 配置值
	Status      int       `json:"status"      orm:"status"      description:"状态:80=启用,99=禁用"` // 状态:80=启用,99=禁用
	CreatedAt   time.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`           // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`           // 更新时间
}
