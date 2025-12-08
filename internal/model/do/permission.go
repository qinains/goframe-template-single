// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Permission is the golang structure of table permission for DAO operations like Where/Data.
type Permission struct {
	g.Meta    `orm:"table:permission, do:true"`
	Id        any // 权限ID
	Name      any // 权限名称
	Code      any // 权限编码
	Type      any // 权限类型: menu=菜单, button=按钮, api=接口
	Path      any // 路径
	Method    any // HTTP方法
	ParentId  any // 父级ID
	SortOrder any // 排序
	Status    any // 状态:80=启用,99=禁用
	CreatedAt any // 创建时间
	UpdatedAt any // 更新时间
	DeletedAt any // 删除时间
}
