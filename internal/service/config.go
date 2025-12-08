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
	IConfig interface {
		// GetConfig 获取单个配置值，带1小时缓存
		GetConfig(ctx context.Context, in *model.GetConfigInput) (*model.GetConfigOutput, error)
		// GetConfigByGroup 根据组获取所有配置，减少数据库查询，并缓存
		GetConfigByGroup(ctx context.Context, in *model.GetConfigByGroupInput) (*model.GetConfigByGroupOutput, error)
		// SetConfig 设置配置值
		SetConfig(ctx context.Context, in *model.SetConfigInput) (*model.SetConfigOutput, error)
		// DeleteConfig 删除配置
		DeleteConfig(ctx context.Context, in *model.DeleteConfigInput) (*model.DeleteConfigOutput, error)
		// ClearConfigCache 清除配置缓存
		ClearConfigCache(ctx context.Context, in *model.ClearConfigCacheInput) (*model.ClearConfigCacheOutput, error)
	}
)

var (
	localConfig IConfig
)

func Config() IConfig {
	if localConfig == nil {
		panic("implement not found for interface IConfig, forgot register?")
	}
	return localConfig
}

func RegisterConfig(i IConfig) {
	localConfig = i
}
