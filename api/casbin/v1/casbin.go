package v1

import (
	"goframe-template-single/internal/consts"

	"github.com/gogf/gf/v2/frame/g"
)

type (
	// 用户信息
	UserInfo struct {
		UserId   uint64            `json:"userId" dc:"用户ID"`
		Username string            `json:"username" dc:"用户名"`
		Email    string            `json:"email" dc:"邮箱"`
		Phone    string            `json:"phone" dc:"手机号"`
		Status   consts.UserStatus `json:"status" dc:"状态:10=激活,20=禁用"`
	}

	// 获取用户列表请求
	UserListReq struct {
		g.Meta   `method:"get" path:"/casbin/user/list" summary:"获取用户列表" tags:"Casbin权限管理"`
		Page     int    `json:"page" dc:"页码" v:"required|min:1"`
		Size     int    `json:"size" dc:"每页数量" v:"required|min:1|max:100"`
		Username string `json:"username" dc:"用户名搜索"`
	}

	// 获取用户列表响应
	UserListRes struct {
		List  []*UserInfo `json:"list" dc:"用户列表"`
		Total int         `json:"total" dc:"总数"`
		Page  int         `json:"page" dc:"当前页码"`
	}

	// 创建用户请求
	CreateUserReq struct {
		g.Meta   `method:"post" path:"/casbin/user/create" summary:"创建用户" tags:"Casbin权限管理"`
		Username string   `json:"username" dc:"用户名" v:"required|length:3,20"`
		Password string   `json:"password" dc:"密码" v:"required|length:6,32"`
		Email    string   `json:"email" dc:"邮箱" v:"email"`
		Phone    string   `json:"phone" dc:"手机号"`
		RoleIds  []uint64 `json:"roleIds" dc:"角色ID列表"`
	}

	// 创建用户响应
	CreateUserRes struct {
		UserId uint64 `json:"userId" dc:"用户ID"`
	}

	// 更新用户请求
	UpdateUserReq struct {
		g.Meta   `method:"put" path:"/casbin/user/update" summary:"更新用户" tags:"Casbin权限管理"`
		UserId   uint64   `json:"userId" dc:"用户ID" v:"required"`
		Username string   `json:"username" dc:"用户名" v:"length:3,20"`
		Email    string   `json:"email" dc:"邮箱" v:"email"`
		Phone    string   `json:"phone" dc:"手机号"`
		RoleIds  []uint64 `json:"roleIds" dc:"角色ID列表"`
	}

	// 更新用户响应
	UpdateUserRes struct{}

	// 删除用户请求
	DeleteUserReq struct {
		g.Meta `method:"delete" path:"/casbin/user/delete" summary:"删除用户" tags:"Casbin权限管理"`
		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// 删除用户响应
	DeleteUserRes struct{}

	// 获取角色列表请求
	RoleListReq struct {
		g.Meta `method:"get" path:"/casbin/role/list" summary:"获取角色列表" tags:"Casbin权限管理"`
	}

	// 获取角色列表响应
	RoleListRes struct {
		List []*RoleInfo `json:"list" dc:"角色列表"`
	}

	// 角色信息
	RoleInfo struct {
		Id          uint64            `json:"id" dc:"角色ID"`
		Name        string            `json:"name" dc:"角色名称"`
		Code        string            `json:"code" dc:"角色编码"`
		Description string            `json:"description" dc:"角色描述"`
		Status      consts.RoleStatus `json:"status" dc:"状态:10=启用,99=禁用"`
	}

	// 创建角色请求
	CreateRoleReq struct {
		g.Meta      `method:"post" path:"/casbin/role/create" summary:"创建角色" tags:"Casbin权限管理"`
		Name        string `json:"name" dc:"角色名称" v:"required|length:2,50"`
		Code        string `json:"code" dc:"角色编码" v:"required|length:2,50"`
		Description string `json:"description" dc:"角色描述"`
	}

	// 创建角色响应
	CreateRoleRes struct {
		RoleId uint64 `json:"roleId" dc:"角色ID"`
	}

	// 更新角色请求
	UpdateRoleReq struct {
		g.Meta      `method:"put" path:"/casbin/role/update" summary:"更新角色" tags:"Casbin权限管理"`
		RoleId      uint64 `json:"roleId" dc:"角色ID" v:"required"`
		Name        string `json:"name" dc:"角色名称" v:"length:2,50"`
		Code        string `json:"code" dc:"角色编码" v:"length:2,50"`
		Description string `json:"description" dc:"角色描述"`
	}

	// 更新角色响应
	UpdateRoleRes struct{}

	// 删除角色请求
	DeleteRoleReq struct {
		g.Meta `method:"delete" path:"/casbin/role/delete" summary:"删除角色" tags:"Casbin权限管理"`
		RoleId uint64 `json:"roleId" dc:"角色ID" v:"required"`
	}

	// 删除角色响应
	DeleteRoleRes struct{}

	// 获取权限列表请求
	PermissionListReq struct {
		g.Meta `method:"get" path:"/casbin/permission/list" summary:"获取权限列表" tags:"Casbin权限管理"`
	}

	// 获取权限列表响应
	PermissionListRes struct {
		List []*PermissionInfo `json:"list" dc:"权限列表"`
	}

	// 权限信息
	PermissionInfo struct {
		Id        uint64                  `json:"id" dc:"权限ID"`
		Name      string                  `json:"name" dc:"权限名称"`
		Code      string                  `json:"code" dc:"权限编码"`
		Type      string                  `json:"type" dc:"权限类型"`
		Path      string                  `json:"path" dc:"路径"`
		Method    string                  `json:"method" dc:"HTTP方法"`
		ParentId  uint64                  `json:"parentId" dc:"父级ID"`
		SortOrder int                     `json:"sortOrder" dc:"排序"`
		Status    consts.PermissionStatus `json:"status" dc:"状态:10=启用,99=禁用"`
	}

	// 检查权限请求
	CheckPermissionReq struct {
		g.Meta   `method:"post" path:"/casbin/check" summary:"检查权限" tags:"Casbin权限管理"`
		UserId   uint64 `json:"userId" dc:"用户ID" v:"required"`
		Resource string `json:"resource" dc:"资源" v:"required"`
		Action   string `json:"action" dc:"动作" v:"required"`
	}

	// 检查权限响应
	CheckPermissionRes struct {
		Allowed bool `json:"allowed" dc:"是否允许"`
	}

	// 添加策略请求
	AddPolicyReq struct {
		g.Meta   `method:"post" path:"/casbin/policy/add" summary:"添加权限策略" tags:"Casbin权限管理"`
		RoleCode string `json:"roleCode" dc:"角色编码" v:"required"`
		Resource string `json:"resource" dc:"资源" v:"required"`
		Action   string `json:"action" dc:"动作" v:"required"`
	}

	// 添加策略响应
	AddPolicyRes struct{}

	// 删除策略请求
	RemovePolicyReq struct {
		g.Meta   `method:"post" path:"/casbin/policy/remove" summary:"删除权限策略" tags:"Casbin权限管理"`
		RoleCode string `json:"roleCode" dc:"角色编码" v:"required"`
		Resource string `json:"resource" dc:"资源" v:"required"`
		Action   string `json:"action" dc:"动作" v:"required"`
	}

	// 删除策略响应
	RemovePolicyRes struct{}

	// 获取策略列表请求
	PolicyListReq struct {
		g.Meta `method:"get" path:"/casbin/policy/list" summary:"获取策略列表" tags:"Casbin权限管理"`
	}

	// 获取策略列表响应
	PolicyListRes struct {
		List [][]string `json:"list" dc:"策略列表"`
	}

	// 为用户添加角色请求
	AddUserRoleReq struct {
		g.Meta   `method:"post" path:"/casbin/user/role/add" summary:"为用户添加角色" tags:"Casbin权限管理"`
		UserId   uint64 `json:"userId" dc:"用户ID" v:"required"`
		RoleCode string `json:"roleCode" dc:"角色编码" v:"required"`
	}

	// 为用户添加角色响应
	AddUserRoleRes struct{}

	// 移除用户角色请求
	RemoveUserRoleReq struct {
		g.Meta   `method:"post" path:"/casbin/user/role/remove" summary:"移除用户角色" tags:"Casbin权限管理"`
		UserId   uint64 `json:"userId" dc:"用户ID" v:"required"`
		RoleCode string `json:"roleCode" dc:"角色编码" v:"required"`
	}

	// 移除用户角色响应
	RemoveUserRoleRes struct{}

	// 获取用户角色请求
	UserRolesReq struct {
		g.Meta `method:"get" path:"/casbin/user/roles" summary:"获取用户角色" tags:"Casbin权限管理"`
		UserId uint64 `json:"userId" dc:"用户ID" v:"required"`
	}

	// 获取用户角色响应
	UserRolesRes struct {
		Roles []string `json:"roles" dc:"角色列表"`
	}
)
