// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package casbin

import (
	"context"

	"goframe-template-single/api/casbin/v1"
)

type ICasbinV1 interface {
	UserList(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error)
	CreateUser(ctx context.Context, req *v1.CreateUserReq) (res *v1.CreateUserRes, err error)
	UpdateUser(ctx context.Context, req *v1.UpdateUserReq) (res *v1.UpdateUserRes, err error)
	DeleteUser(ctx context.Context, req *v1.DeleteUserReq) (res *v1.DeleteUserRes, err error)
	RoleList(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error)
	CreateRole(ctx context.Context, req *v1.CreateRoleReq) (res *v1.CreateRoleRes, err error)
	UpdateRole(ctx context.Context, req *v1.UpdateRoleReq) (res *v1.UpdateRoleRes, err error)
	DeleteRole(ctx context.Context, req *v1.DeleteRoleReq) (res *v1.DeleteRoleRes, err error)
	PermissionList(ctx context.Context, req *v1.PermissionListReq) (res *v1.PermissionListRes, err error)
	CheckPermission(ctx context.Context, req *v1.CheckPermissionReq) (res *v1.CheckPermissionRes, err error)
	AddPolicy(ctx context.Context, req *v1.AddPolicyReq) (res *v1.AddPolicyRes, err error)
	RemovePolicy(ctx context.Context, req *v1.RemovePolicyReq) (res *v1.RemovePolicyRes, err error)
	PolicyList(ctx context.Context, req *v1.PolicyListReq) (res *v1.PolicyListRes, err error)
	AddUserRole(ctx context.Context, req *v1.AddUserRoleReq) (res *v1.AddUserRoleRes, err error)
	RemoveUserRole(ctx context.Context, req *v1.RemoveUserRoleReq) (res *v1.RemoveUserRoleRes, err error)
	UserRoles(ctx context.Context, req *v1.UserRolesReq) (res *v1.UserRolesRes, err error)
}
