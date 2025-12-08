package casbin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"

	"github.com/casbin/casbin/v2"
	casbinModel "github.com/casbin/casbin/v2/model"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

var (
	defaultEnforcer *casbin.Enforcer
)

// EnforcerManager Casbin执行器管理器
type EnforcerManager struct {
	db        gdb.DB
	enforcer  *casbin.Enforcer
	modelText string
}

// Config Casbin配置结构
type Config struct {
	EnableLog        bool          `json:"enableLog"`        // 是否启用日志
	EnableEnforce    bool          `json:"enableEnforce"`    // 是否启用权限检查
	AutoLoad         bool          `json:"autoLoad"`         // 是否自动加载策略
	AutoLoadInterval time.Duration `json:"autoLoadInterval"` // 自动加载间隔
	PolicyTable      string        `json:"policyTable"`      // 策略表名
	ModelConfig      string        `json:"modelConfig"`      // 模型配置
}

// NewEnforcerManager 创建Casbin执行器管理器
func NewEnforcerManager(db gdb.DB) (*EnforcerManager, error) {
	manager := &EnforcerManager{
		db: db,
	}

	// 从数据库加载配置
	config, err := manager.loadConfig()
	if err != nil {
		return nil, fmt.Errorf("加载Casbin配置失败: %w", err)
	}

	// 创建适配器
	adapter, err := NewAdapter(db, config.PolicyTable)
	if err != nil {
		return nil, fmt.Errorf("创建Casbin适配器失败: %w", err)
	}

	// 创建模型
	model, err := casbinModel.NewModelFromString(config.ModelConfig)
	if err != nil {
		return nil, fmt.Errorf("创建Casbin模型失败: %w", err)
	}

	// 创建执行器
	enforcer, err := casbin.NewEnforcer(model, adapter)
	if err != nil {
		return nil, fmt.Errorf("创建Casbin执行器失败: %w", err)
	}

	// 配置执行器
	enforcer.EnableLog(config.EnableLog)
	enforcer.EnableEnforce(config.EnableEnforce)
	enforcer.EnableAutoSave(true)

	manager.enforcer = enforcer
	manager.modelText = config.ModelConfig

	// 如果启用自动加载
	if config.AutoLoad && config.AutoLoadInterval > 0 {
		go manager.startAutoLoad(config.AutoLoadInterval)
	}

	return manager, nil
}

// GetEnforcer 获取执行器实例
func (m *EnforcerManager) GetEnforcer() *casbin.Enforcer {
	return m.enforcer
}

// loadConfig 从数据库加载配置
func (m *EnforcerManager) loadConfig() (*Config, error) {
	ctx := context.Background()

	// 获取casbin组的所有配置
	configGroup, err := service.Config().GetConfigByGroup(ctx, &model.GetConfigByGroupInput{
		Group: "casbin",
	})
	if err != nil {
		return nil, err
	}

	configs := configGroup.Configs
	config := &Config{
		EnableLog:        true,
		EnableEnforce:    true,
		AutoLoad:         true,
		AutoLoadInterval: 60 * time.Second,
		PolicyTable:      "casbin",
		ModelConfig:      getDefaultModelConfig(),
	}

	// 解析配置
	for key, value := range configs {
		switch key {
		case consts.ConfigKeyCasbinEnableLog:
			config.EnableLog = strings.ToLower(value) == "true"
		case consts.ConfigKeyCasbinEnableEnforce:
			config.EnableEnforce = strings.ToLower(value) == "true"
		case consts.ConfigKeyCasbinAutoLoad:
			config.AutoLoad = strings.ToLower(value) == "true"
		case consts.ConfigKeyCasbinAutoLoadInterval:
			if interval, err := time.ParseDuration(value + "s"); err == nil {
				config.AutoLoadInterval = interval
			}
		case consts.ConfigKeyCasbinPolicyTable:
			if value != "" {
				config.PolicyTable = value
			}
		case consts.ConfigKeyCasbinModelConfig:
			if value != "" {
				config.ModelConfig = value
			}
		}
	}

	return config, nil
}

// startAutoLoad 启动自动加载
func (m *EnforcerManager) startAutoLoad(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		if err := m.enforcer.LoadPolicy(); err != nil {
			g.Log().Errorf(context.Background(), "自动加载Casbin策略失败: %v", err)
		}
	}
}

// Enforce 检查权限
func (m *EnforcerManager) Enforce(sub, obj, act string) (bool, error) {
	return m.enforcer.Enforce(sub, obj, act)
}

// BatchEnforce 批量检查权限
func (m *EnforcerManager) BatchEnforce(requests [][]any) ([]bool, error) {
	return m.enforcer.BatchEnforce(requests)
}

// AddPolicy 添加策略
func (m *EnforcerManager) AddPolicy(params ...any) (bool, error) {
	rule := make([]string, len(params))
	for i, p := range params {
		rule[i] = fmt.Sprintf("%v", p)
	}
	return m.enforcer.AddPolicy(rule)
}

// RemovePolicy 删除策略
func (m *EnforcerManager) RemovePolicy(params ...any) (bool, error) {
	rule := make([]string, len(params))
	for i, p := range params {
		rule[i] = fmt.Sprintf("%v", p)
	}
	return m.enforcer.RemovePolicy(rule)
}

// UpdatePolicy 更新策略
func (m *EnforcerManager) UpdatePolicy(oldParams, newParams []any) (bool, error) {
	oldRule := make([]string, len(oldParams))
	for i, p := range oldParams {
		oldRule[i] = fmt.Sprintf("%v", p)
	}

	newRule := make([]string, len(newParams))
	for i, p := range newParams {
		newRule[i] = fmt.Sprintf("%v", p)
	}

	return m.enforcer.UpdatePolicy(oldRule, newRule)
}

// GetPolicy 获取所有策略
func (m *EnforcerManager) GetPolicy() [][]string {
	policies, _ := m.enforcer.GetPolicy()
	return policies
}

// GetGroupingPolicy 获取所有分组策略
func (m *EnforcerManager) GetGroupingPolicy() [][]string {
	policies, _ := m.enforcer.GetGroupingPolicy()
	return policies
}

// GetRolesForUser 获取用户的所有角色
func (m *EnforcerManager) GetRolesForUser(user string) ([]string, error) {
	return m.enforcer.GetRolesForUser(user)
}

// GetUsersForRole 获取角色的所有用户
func (m *EnforcerManager) GetUsersForRole(role string) ([]string, error) {
	return m.enforcer.GetUsersForRole(role)
}

// HasRoleForUser 检查用户是否有指定角色
func (m *EnforcerManager) HasRoleForUser(user, role string) (bool, error) {
	return m.enforcer.HasRoleForUser(user, role)
}

// AddRoleForUser 为用户添加角色
func (m *EnforcerManager) AddRoleForUser(user, role string) (bool, error) {
	return m.enforcer.AddRoleForUser(user, role)
}

// RemoveRoleForUser 移除用户的角色
func (m *EnforcerManager) RemoveRoleForUser(user, role string) (bool, error) {
	return m.enforcer.DeleteRoleForUser(user, role)
}

// GetPermissionsForUser 获取用户的所有权限
func (m *EnforcerManager) GetPermissionsForUser(user string) [][]string {
	permissions, _ := m.enforcer.GetPermissionsForUser(user)
	return permissions
}

// HasPermissionForUser 检查用户是否有指定权限
func (m *EnforcerManager) HasPermissionForUser(user, obj, act string) (bool, error) {
	return m.enforcer.HasPermissionForUser(user, obj, act)
}

// GetImplicitPermissionsForUser 获取用户的隐式权限（包括角色继承的权限）
func (m *EnforcerManager) GetImplicitPermissionsForUser(user string) [][]string {
	permissions, _ := m.enforcer.GetImplicitPermissionsForUser(user)
	return permissions
}

// GetImplicitRolesForUser 获取用户的隐式角色（包括角色继承）
func (m *EnforcerManager) GetImplicitRolesForUser(user string) []string {
	roles, _ := m.enforcer.GetImplicitRolesForUser(user)
	return roles
}

// GetNamedPolicy 获取指定类型的策略
func (m *EnforcerManager) GetNamedPolicy(ptype string) [][]string {
	policies, _ := m.enforcer.GetNamedPolicy(ptype)
	return policies
}

// AddNamedPolicy 添加指定类型的策略
func (m *EnforcerManager) AddNamedPolicy(ptype string, params ...any) (bool, error) {
	rule := make([]string, len(params))
	for i, p := range params {
		rule[i] = fmt.Sprintf("%v", p)
	}
	return m.enforcer.AddNamedPolicy(ptype, rule)
}

// RemoveNamedPolicy 删除指定类型的策略
func (m *EnforcerManager) RemoveNamedPolicy(ptype string, params ...any) (bool, error) {
	rule := make([]string, len(params))
	for i, p := range params {
		rule[i] = fmt.Sprintf("%v", p)
	}
	return m.enforcer.RemoveNamedPolicy(ptype, rule)
}

// RemoveGroupingPolicy 删除用户角色关联策略
func (m *EnforcerManager) RemoveGroupingPolicy(params ...any) (bool, error) {
	rule := make([]string, len(params))
	for i, p := range params {
		rule[i] = fmt.Sprintf("%v", p)
	}
	return m.enforcer.RemoveGroupingPolicy(rule)
}

// RemoveNamedGroupingPolicy 删除指定类型的用户角色关联策略
func (m *EnforcerManager) RemoveNamedGroupingPolicy(ptype string, params ...any) (bool, error) {
	rule := make([]string, len(params))
	for i, p := range params {
		rule[i] = fmt.Sprintf("%v", p)
	}
	return m.enforcer.RemoveNamedGroupingPolicy(ptype, rule)
}

// getDefaultModelConfig 获取默认模型配置
func getDefaultModelConfig() string {
	return `[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act`
}

// InitDefaultEnforcer 初始化默认执行器
func InitDefaultEnforcer(db gdb.DB) error {
	manager, err := NewEnforcerManager(db)
	if err != nil {
		return err
	}
	defaultEnforcer = manager.GetEnforcer()
	return nil
}

// GetDefaultEnforcer 获取默认执行器
func GetDefaultEnforcer() *casbin.Enforcer {
	return defaultEnforcer
}

// Enforce 使用默认执行器检查权限
func Enforce(sub, obj, act string) (bool, error) {
	if defaultEnforcer == nil {
		return false, errors.New("default enforcer not initialized")
	}
	return defaultEnforcer.Enforce(sub, obj, act)
}
