package consts

// =====================================================
// 核心基础状态常量 - 最通用的系统状态
// =====================================================

// 用户状态常量
type UserStatus int8

const (
	UserStatusAll      UserStatus = 0  // 全部
	UserStatusEnabled  UserStatus = 80 // 启用
	UserStatusDisabled UserStatus = 99 // 禁用
)

// 角色状态常量
type RoleStatus int8

const (
	RoleStatusAll      RoleStatus = 0  // 全部
	RoleStatusEnabled  RoleStatus = 80 // 启用
	RoleStatusDisabled RoleStatus = 99 // 禁用
)

// 权限状态常量
type PermissionStatus int8

const (
	PermissionStatusAll      PermissionStatus = 0  // 全部
	PermissionStatusEnabled  PermissionStatus = 80 // 启用
	PermissionStatusDisabled PermissionStatus = 99 // 禁用
)

// 配置状态常量
type ConfigStatus int8

const (
	ConfigStatusAll      ConfigStatus = 0  // 全部
	ConfigStatusEnabled  ConfigStatus = 80 // 启用
	ConfigStatusDisabled ConfigStatus = 99 // 禁用
)

// i18n模板状态常量
type I18NStatus int8

const (
	I18NStatusAll      I18NStatus = 0  // 全部
	I18NStatusEnabled  I18NStatus = 80 // 启用
	I18NStatusDisabled I18NStatus = 99 // 禁用
)
