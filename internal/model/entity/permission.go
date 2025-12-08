// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"time"
)

// Permission is the golang structure for table permission.
type Permission struct {
	Id        uint64    `json:"id"        orm:"id"         description:"权限ID"`                             // 权限ID
	Name      string    `json:"name"      orm:"name"       description:"权限名称"`                             // 权限名称
	Code      string    `json:"code"      orm:"code"       description:"权限编码"`                             // 权限编码
	Type      string    `json:"type"      orm:"type"       description:"权限类型: menu=菜单, button=按钮, api=接口"` // 权限类型: menu=菜单, button=按钮, api=接口
	Path      string    `json:"path"      orm:"path"       description:"路径"`                               // 路径
	Method    string    `json:"method"    orm:"method"     description:"HTTP方法"`                           // HTTP方法
	ParentId  uint64    `json:"parentId"  orm:"parent_id"  description:"父级ID"`                             // 父级ID
	SortOrder int       `json:"sortOrder" orm:"sort_order" description:"排序"`                               // 排序
	Status    int       `json:"status"    orm:"status"     description:"状态:80=启用,99=禁用"`                   // 状态:80=启用,99=禁用
	CreatedAt time.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                             // 创建时间
	UpdatedAt time.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                             // 更新时间
	DeletedAt time.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`                             // 删除时间
}
