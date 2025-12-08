// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/entity"

	"github.com/gogf/gf/v2/database/gdb"
)

type (
	IAuth interface {
		// Token OAuth2 Client Credentials授权获取访问令牌
		Token(ctx context.Context, in *model.TokenInput) (out *model.TokenOutput, err error)
		// Register 用户注册
		Register(ctx context.Context, in *model.RegisterInput) (out *model.RegisterOutput, err error)
		// Login 用户登录
		Login(ctx context.Context, in *model.LoginInput) (out *model.LoginOutput, err error)
		// GetProfile 获取用户资料
		GetProfile(ctx context.Context, in *model.GetProfileInput) (out *model.GetProfileOutput, err error)
		// GetUserSubject 获取用户主体标识
		GetUserSubject(ctx context.Context, userId uint64) string
		// Init 初始化Casbin管理器
		Init(ctx context.Context, db gdb.DB) error
		// GetUserRoles 获取用户角色列表
		GetUserRoles(ctx context.Context, userId uint64) []string
		// CheckPermission 检查用户权限
		CheckPermission(ctx context.Context, userId uint64, resource string, action string) (bool, error)
		// HasRole 检查用户是否有指定角色
		HasRole(ctx context.Context, userId uint64, roleCode string) (bool, error)
		// AddPolicy 添加权限策略
		AddPolicy(ctx context.Context, roleCode string, resource string, action string) error
		// RemovePolicy 删除权限策略
		RemovePolicy(ctx context.Context, roleCode string, resource string, action string) error
		// GetPolicies 获取所有权限策略
		GetPolicies(ctx context.Context) [][]string
		// AddRoleForUser 为用户添加角色
		AddRoleForUser(ctx context.Context, userId uint64, roleCode string) error
		// RemoveRoleForUser 移除用户的角色
		RemoveRoleForUser(ctx context.Context, userId uint64, roleCode string) error
		// GetUserList 获取用户列表
		GetUserList(ctx context.Context, page int, size int) ([]*entity.User, int, error)
		// GetRoleList 获取角色列表
		GetRoleList(ctx context.Context) ([]*entity.Role, error)
		// GetPermissionList 获取权限列表
		GetPermissionList(ctx context.Context) ([]*entity.Permission, error)
		// CreateUser 创建用户
		CreateUser(ctx context.Context, username string, password string, email string, phone string, roleIds []uint64) (*entity.User, error)
		// UpdateUser 更新用户
		UpdateUser(ctx context.Context, userId uint64, username string, email string, phone string, roleIds []uint64) error
		// DeleteUser 删除用户
		DeleteUser(ctx context.Context, userId uint64) error
		// CreateRole 创建角色
		CreateRole(ctx context.Context, name string, code string, description string) (*entity.Role, error)
		// UpdateRole 更新角色
		UpdateRole(ctx context.Context, roleId uint64, name string, code string, description string) error
		// DeleteRole 删除角色
		DeleteRole(ctx context.Context, roleId uint64) error
	}
)

var (
	localAuth IAuth
)

func Auth() IAuth {
	if localAuth == nil {
		panic("implement not found for interface IAuth, forgot register?")
	}
	return localAuth
}

func RegisterAuth(i IAuth) {
	localAuth = i
}
