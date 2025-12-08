// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"goframe-template-single/internal/model"
)

type (
	ICasbin interface {
		// Init 初始化Casbin
		Init(ctx context.Context) error
		// CheckPermission 检查权限
		CheckPermission(ctx context.Context, in *model.CheckPermissionInput) (out *model.CheckPermissionOutput, err error)
		// AddPolicy 添加权限策略
		AddPolicy(ctx context.Context, in *model.PolicyInput) (out uint64, err error)
		// RemovePolicy 删除权限策略
		RemovePolicy(ctx context.Context, in *model.PolicyInput) error
		// UpdatePolicy 更新权限策略
		UpdatePolicy(ctx context.Context, oldPolicy *model.PolicyInput, newPolicy *model.PolicyInput) error
		// GetPolicyList 获取权限策略列表
		GetPolicyList(ctx context.Context, in *model.GetPolicyListInput) (out *model.GetPolicyListOutput, err error)
		// AddRole 添加角色
		AddRole(ctx context.Context, in *model.RoleInput) error
		// RemoveRole 删除角色
		RemoveRole(ctx context.Context, in *model.RoleInput) error
		// GetRoleList 获取角色列表
		GetRoleList(ctx context.Context, in *model.GetRoleListInput) (out *model.GetRoleListOutput, err error)
		// BatchAddPolicy 批量添加策略
		BatchAddPolicy(ctx context.Context, policies []*model.PolicyInput) (successCount int, failedItems []string, err error)
		// BatchRemovePolicy 批量删除策略
		BatchRemovePolicy(ctx context.Context, policies []*model.PolicyInput) (successCount int, failedItems []string, err error)
		// GetEnforcer 获取执行器（供中间件使用）
		GetEnforcer() any
		// GetConfig 获取Casbin配置
		GetConfig(ctx context.Context) (*model.CasbinConfig, error)
	}
)

var (
	localCasbin ICasbin
)

func Casbin() ICasbin {
	if localCasbin == nil {
		panic("implement not found for interface ICasbin, forgot register?")
	}
	return localCasbin
}

func RegisterCasbin(i ICasbin) {
	localCasbin = i
}
