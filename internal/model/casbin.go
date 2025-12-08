package model

import (
	v1 "goframe-template-single/api/casbin/v1"
)

// PolicyInput 权限策略输入
type PolicyInput struct {
	Subject string `json:"subject" dc:"主体（用户或角色）" v:"required"`
	Object  string `json:"object" dc:"对象（资源）" v:"required"`
	Action  string `json:"action" dc:"操作" v:"required"`
}

// PolicyOutput 权限策略输出
type PolicyOutput struct {
	Id      uint64 `json:"id" dc:"ID"`
	Subject string `json:"subject" dc:"主体（用户或角色）"`
	Object  string `json:"object" dc:"对象（资源）"`
	Action  string `json:"action" dc:"操作"`
	Ptype   string `json:"ptype" dc:"策略类型"`
}

// RoleInput 角色输入
type RoleInput struct {
	Role string `json:"role" dc:"角色名" v:"required"`
	User string `json:"user" dc:"用户名" v:"required"`
}

// RoleOutput 角色输出
type RoleOutput struct {
	Role string `json:"role" dc:"角色名"`
	User string `json:"user" dc:"用户名"`
}

// CheckPermissionInput 检查权限输入
type CheckPermissionInput struct {
	Subject string `json:"subject" dc:"主体（用户或角色）" v:"required"`
	Object  string `json:"object" dc:"对象（资源）" v:"required"`
	Action  string `json:"action" dc:"操作" v:"required"`
}

// CheckPermissionOutput 检查权限输出
type CheckPermissionOutput struct {
	Allowed bool `json:"allowed" dc:"是否允许访问"`
}

// GetPolicyListInput 获取策略列表输入
type GetPolicyListInput struct {
	Page    int    `json:"page" dc:"页码" v:"required|min:1"`
	Size    int    `json:"size" dc:"每页数量" v:"required|min:1|max:100"`
	Subject string `json:"subject" dc:"主体（用户或角色）"`
	Object  string `json:"object" dc:"对象（资源）"`
	Action  string `json:"action" dc:"操作"`
}

// GetPolicyListOutput 获取策略列表输出
type GetPolicyListOutput struct {
	List  []*PolicyOutput `json:"list" dc:"策略列表"`
	Total int             `json:"total" dc:"总数"`
}

// GetRoleListInput 获取角色列表输入
type GetRoleListInput struct {
	Page int    `json:"page" dc:"页码" v:"required|min:1"`
	Size int    `json:"size" dc:"每页数量" v:"required|min:1|max:100"`
	Role string `json:"role" dc:"角色名"`
	User string `json:"user" dc:"用户名"`
}

// GetRoleListOutput 获取角色列表输出
type GetRoleListOutput struct {
	List  []*RoleOutput `json:"list" dc:"角色列表"`
	Total int           `json:"total" dc:"总数"`
}

// BatchAddPolicyInput 批量添加策略输入
type BatchAddPolicyInput struct {
	Policies []v1.AddPolicyReq `json:"policies" dc:"策略列表" v:"required"`
}

// BatchAddRoleInput 批量添加角色输入
type BatchAddRoleInput struct {
	Roles []v1.CreateRoleReq `json:"roles" dc:"角色列表" v:"required"`
}
