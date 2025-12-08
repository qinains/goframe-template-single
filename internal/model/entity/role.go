// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Role is the golang structure for table role.
type Role struct {
	Id          uint64    `json:"id"          orm:"id"          description:"角色ID"`           // 角色ID
	Name        string    `json:"name"        orm:"name"        description:"角色名称"`           // 角色名称
	Code        string    `json:"code"        orm:"code"        description:"角色编码"`           // 角色编码
	Description string    `json:"description" orm:"description" description:"角色描述"`           // 角色描述
	Status      int       `json:"status"      orm:"status"      description:"状态:80=启用,99=禁用"` // 状态:80=启用,99=禁用
	CreatedAt   time.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`           // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`           // 更新时间
	DeletedAt   time.Time `json:"deletedAt"   orm:"deleted_at"  description:"删除时间"`           // 删除时间
}
