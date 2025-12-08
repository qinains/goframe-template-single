// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// RolePermission is the golang structure for table role_permission.
type RolePermission struct {
	Id           uint64    `json:"id"           orm:"id"            description:"主键ID"` // 主键ID
	RoleId       uint64    `json:"roleId"       orm:"role_id"       description:"角色ID"` // 角色ID
	PermissionId uint64    `json:"permissionId" orm:"permission_id" description:"权限ID"` // 权限ID
	CreatedAt    time.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"` // 创建时间
}
