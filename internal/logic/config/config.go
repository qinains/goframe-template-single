package config

import (
	"context"
	"fmt"
	"time"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type sConfig struct{}

func New() *sConfig {
	return &sConfig{}
}

func init() {
	// 注册配置服务
	service.RegisterConfig(New())
}

// GetConfig 获取单个配置值，带1小时缓存
func (s *sConfig) GetConfig(ctx context.Context, in *model.GetConfigInput) (*model.GetConfigOutput, error) {
	if in.Key == "" {
		return nil, errcode.New(ctx, errcode.ConfigKeyEmpty)
	}

	// 构建缓存key
	cacheKey := fmt.Sprintf("config:%s", in.Key)

	// 查询配置，使用1小时缓存
	var configEntity *entity.Config
	err := dao.Config.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     cacheKey,
			Duration: time.Hour, // 1小时缓存
			Force:    false,
		}).
		Where(do.Config{
			Key:    in.Key,
			Status: consts.ConfigStatusEnabled,
		}).
		Scan(&configEntity)

	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	// 如果没有找到配置，返回默认值
	value := in.Default
	if configEntity != nil {
		value = configEntity.Value
	}

	return &model.GetConfigOutput{
		Key:   in.Key,
		Value: value,
	}, nil
}

// GetConfigByGroup 根据组获取所有配置，减少数据库查询，并缓存
func (s *sConfig) GetConfigByGroup(ctx context.Context, in *model.GetConfigByGroupInput) (*model.GetConfigByGroupOutput, error) {
	if in.Group == "" {
		return nil, errcode.New(ctx, errcode.ConfigGroupEmpty)
	}

	// 构建缓存key
	cacheKey := fmt.Sprintf("config_group:%s", in.Group)

	// 查询该组下的所有配置，使用1小时缓存
	var configEntities []*entity.Config
	err := dao.Config.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     cacheKey,
			Duration: time.Hour, // 1小时缓存
			Force:    false,
		}).
		Where(do.Config{
			Group:  in.Group,
			Status: consts.ConfigStatusEnabled,
		}).
		OrderAsc(dao.Config.Columns().Key).
		Scan(&configEntities)

	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	// 转换为键值对
	configs := make(map[string]string)
	for _, config := range configEntities {
		configs[config.Key] = config.Value
	}

	return &model.GetConfigByGroupOutput{
		Group:   in.Group,
		Configs: configs,
	}, nil
}

// SetConfig 设置配置值
func (s *sConfig) SetConfig(ctx context.Context, in *model.SetConfigInput) (*model.SetConfigOutput, error) {
	if in.Key == "" {
		return nil, errcode.New(ctx, errcode.ConfigKeyEmpty)
	}

	// 查询现有配置
	var existingConfig *entity.Config
	err := dao.Config.Ctx(ctx).
		Where(do.Config{Key: in.Key}).
		Scan(&existingConfig)

	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	// 使用事务更新配置
	err = dao.Config.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if existingConfig != nil {
			// 更新现有配置
			_, err = dao.Config.Ctx(ctx).
				Where(do.Config{Id: existingConfig.Id}).
				Data(do.Config{
					Value:     in.Value,
					Status:    consts.ConfigStatusEnabled,
					UpdatedAt: nil, // 数据库自动更新
				}).
				Update()
			if err != nil {
				return errcode.New(ctx, errcode.CommonDatabaseError, err)
			}
		} else {
			// 插入新配置
			_, err = dao.Config.Ctx(ctx).
				Data(do.Config{
					Key:         in.Key,
					Value:       in.Value,
					Status:      consts.ConfigStatusEnabled,
					Description: "",        // 可以后续扩展
					Group:       "default", // 默认组
				}).
				Insert()
			if err != nil {
				return errcode.New(ctx, errcode.CommonDatabaseError, err)
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	// 清除相关缓存
	s.clearRelatedCache(ctx, in.Key, "")

	return &model.SetConfigOutput{
		Success: true,
		Key:     in.Key,
		Value:   in.Value,
	}, nil
}

// DeleteConfig 删除配置
func (s *sConfig) DeleteConfig(ctx context.Context, in *model.DeleteConfigInput) (*model.DeleteConfigOutput, error) {
	if in.Key == "" {
		return nil, errcode.New(ctx, errcode.ConfigKeyEmpty)
	}

	// 查询配置
	var configEntity *entity.Config
	err := dao.Config.Ctx(ctx).
		Where(do.Config{Key: in.Key}).
		Scan(&configEntity)

	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	if configEntity == nil {
		return &model.DeleteConfigOutput{
			Success: true,
			Key:     in.Key,
		}, nil // 配置不存在，认为删除成功
	}

	// 使用事务删除配置（软删除）
	err = dao.Config.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err = dao.Config.Ctx(ctx).
			Where(do.Config{Id: configEntity.Id}).
			Data(do.Config{
				Status: consts.ConfigStatusDisabled,
			}).
			Update()
		return err
	})

	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	// 清除相关缓存
	s.clearRelatedCache(ctx, in.Key, configEntity.Group)

	return &model.DeleteConfigOutput{
		Success: true,
		Key:     in.Key,
	}, nil
}

// ClearConfigCache 清除配置缓存
func (s *sConfig) ClearConfigCache(ctx context.Context, in *model.ClearConfigCacheInput) (*model.ClearConfigCacheOutput, error) {
	// 清除相关缓存
	s.clearRelatedCache(ctx, in.Key, in.Group)

	message := "配置缓存清除成功"
	if in.Key != "" {
		message = fmt.Sprintf("配置键 '%s' 的缓存清除成功", in.Key)
	} else if in.Group != "" {
		message = fmt.Sprintf("配置组 '%s' 的缓存清除成功", in.Group)
	}

	return &model.ClearConfigCacheOutput{
		Success: true,
		Message: message,
	}, nil
}

// clearRelatedCache 清除相关缓存
func (s *sConfig) clearRelatedCache(ctx context.Context, key, group string) {
	if key != "" {
		// 通过重新查询并设置Force: true来清除单个配置缓存
		cacheKey := fmt.Sprintf("config:%s", key)
		_, _ = dao.Config.Ctx(ctx).
			Cache(gdb.CacheOption{
				Name:     cacheKey,
				Duration: -1, // -1表示清除缓存
				Force:    true,
			}).
			Where(do.Config{
				Key:    key,
				Status: consts.ConfigStatusEnabled,
			}).
			Count()
	}

	if group != "" {
		// 通过重新查询并设置Force: true来清除配置组缓存
		cacheKey := fmt.Sprintf("config_group:%s", group)
		_, _ = dao.Config.Ctx(ctx).
			Cache(gdb.CacheOption{
				Name:     cacheKey,
				Duration: -1, // -1表示清除缓存
				Force:    true,
			}).
			Where(do.Config{
				Group:  group,
				Status: consts.ConfigStatusEnabled,
			}).
			Count()
	}

	// 如果没有指定key和group，或者key和group都为空，则记录日志
	if key == "" && group == "" {
		g.Log().Info(ctx, "已请求清除所有配置缓存，建议按具体key或group清除")
	}
}
