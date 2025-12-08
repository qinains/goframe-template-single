# GoFrame 配置管理开发指南

## 核心原则

- **数据库存储**：配置存储在数据库表中，支持动态管理
- **缓存策略**：使用GoFrame的DAO层缓存，提升查询性能
- **状态管理**：通过状态字段控制配置的启用/禁用
- **分组管理**：配置按组分类，便于批量管理
- **事务安全**：配置更新使用事务保证一致性

## 1. 配置系统架构

### 配置管理流程

```
请求配置
    ↓
Logic层处理
    ↓
DAO层查询（带缓存）
    ↓
返回配置值
```

### 配置表结构

配置表包含以下关键字段：
- `key` - 配置键名（唯一标识）
- `value` - 配置值
- `group` - 配置分组（用于批量管理）
- `status` - 状态（启用/禁用）
- `description` - 配置描述
- `created_at` - 创建时间
- `updated_at` - 更新时间

### 状态常量定义

```go
// internal/consts/consts.go
type ConfigStatus int8

const (
    ConfigStatusAll      ConfigStatus = 0  // 全部
    ConfigStatusEnabled  ConfigStatus = 80 // 启用
    ConfigStatusDisabled ConfigStatus = 99 // 禁用
)
```

## 2. 配置服务接口实现

### 服务接口定义（自动生成）

```go
// internal/service/config.go - 由GoFrame CLI自动生成
// DO NOT EDIT - Code generated and maintained by GoFrame CLI tool

package service

import (
    "context"
    "goframe-template-single/internal/model"
)

type (
    IConfig interface {
        GetConfig(ctx context.Context, in *model.GetConfigInput) (*model.GetConfigOutput, error)
        GetConfigByGroup(ctx context.Context, in *model.GetConfigByGroupInput) (*model.GetConfigByGroupOutput, error)
        SetConfig(ctx context.Context, in *model.SetConfigInput) (*model.SetConfigOutput, error)
        DeleteConfig(ctx context.Context, in *model.DeleteConfigInput) (*model.DeleteConfigOutput, error)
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
```

### 模型定义

```go
// internal/model/config.go
package model

// GetConfigInput 获取配置输入结构
type GetConfigInput struct {
    Key     string `json:"key"`     // 配置键名
    Default string `json:"default"` // 默认值
}

// GetConfigOutput 获取配置输出结构
type GetConfigOutput struct {
    Key   string `json:"key"`   // 配置键名
    Value string `json:"value"` // 配置值
}

// SetConfigInput 设置配置输入结构
type SetConfigInput struct {
    Key   string `json:"key"`   // 配置键名
    Value string `json:"value"` // 配置值
}

// SetConfigOutput 设置配置输出结构
type SetConfigOutput struct {
    Success bool   `json:"success"` // 是否成功
    Key     string `json:"key"`     // 配置键名
    Value   string `json:"value"`   // 配置值
}

// GetConfigByGroupInput 根据组获取配置输入结构
type GetConfigByGroupInput struct {
    Group string `json:"group"` // 配置组名
}

// GetConfigByGroupOutput 根据组获取配置输出结构
type GetConfigByGroupOutput struct {
    Group   string            `json:"group"`   // 配置组名
    Configs map[string]string `json:"configs"` // 配置键值对
}

// DeleteConfigInput 删除配置输入结构
type DeleteConfigInput struct {
    Key string `json:"key"` // 配置键名
}

// DeleteConfigOutput 删除配置输出结构
type DeleteConfigOutput struct {
    Success bool   `json:"success"` // 是否成功
    Key     string `json:"key"`     // 删除的配置键名
}

// ClearConfigCacheInput 清除配置缓存输入结构
type ClearConfigCacheInput struct {
    Key   string `json:"key"`   // 可选：指定要清除的配置键
    Group string `json:"group"` // 可选：指定要清除的配置组
}

// ClearConfigCacheOutput 清除配置缓存输出结构
type ClearConfigCacheOutput struct {
    Success bool   `json:"success"` // 是否成功
    Message string `json:"message"` // 操作结果信息
}
```

## 3. 配置Logic层实现

### 获取单个配置

```go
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
```

### 批量获取配置

```go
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
```

### 设置配置

```go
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
```

### 软删除配置

```go
// DeleteConfig 删除配置（软删除）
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
```

## 4. 缓存管理策略

### DAO层缓存模式

项目使用GoFrame的DAO层缓存，通过`Cache()`方法实现：

```go
// 基础缓存使用
dao.Config.Ctx(ctx).
    Cache(gdb.CacheOption{
        Name:     "config:my_key",     // 缓存键名
        Duration: time.Hour,           // 缓存时间
        Force:    false,               // 是否强制刷新
    }).
    Where(condition).
    Scan(&result)
```

### 缓存清除策略

```go
// clearRelatedCache 清除相关缓存
func (s *sConfig) clearRelatedCache(ctx context.Context, key, group string) {
    if key != "" {
        // 清除单个配置缓存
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
        // 清除配置组缓存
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
```

### 表级缓存清除

```go
// 清除整个表的缓存（GoFrame v2.2.0+）
g.DB().GetCore().ClearCache(ctx, dao.User.Table())
g.DB().GetCore().ClearCache(ctx, dao.Config.Table())
```

## 5. 错误处理

### 统一错误码

```go
// internal/logic/errcode/errcode.go
var (
    // ConfigKeyEmpty 配置键名不能为空
    ConfigKeyEmpty = gcode.New(2501, "config.keyEmpty", nil)
    // ConfigGroupEmpty 配置组名不能为空
    ConfigGroupEmpty = gcode.New(2502, "config.groupEmpty", nil)
)
```

### 错误处理模式

```go
// 参数验证
if in.Key == "" {
    return nil, errcode.New(ctx, errcode.ConfigKeyEmpty)
}

// 数据库错误处理
if err != nil {
    return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
}

// 事务错误处理
err = dao.Config.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
    // 业务操作
    return nil
})
if err != nil {
    return nil, err // 事务错误已经包装
}
```

## 6. 配置文件与动态配置结合

### 配置文件结构

```yaml
# manifest/config/config.yaml
server:
  address: ":8081"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"

# 数据库配置
database:
  default:
    link: "mysql:root:11111111@tcp(127.0.0.1:3306)/goframe_payment?charset=utf8mb4&parseTime=true&loc=Local"
    debug: true

# JWT配置（静态配置）
jwt:
  header: "Authorization"
  secret: "abcdefghijklmnopqrstuvwxyz"
  expiresIn: 7776000

# 国际化配置
i18n:
  default: "zh-CN"
  path: "manifest/i18n"
  delimiter: ","
```

### 配置使用原则

1. **静态配置**：不变的系统配置，如服务端口、数据库连接等
2. **动态配置**：业务相关的可变配置，存储在数据库中
3. **混合使用**：优先使用动态配置，不存在时使用静态配置

```go
// 配置获取示例：先查动态配置，再查静态配置
func (s *sConfig) GetConfigWithFallback(ctx context.Context, key string) (string, error) {
    // 1. 先从动态配置获取
    output, err := s.GetConfig(ctx, &model.GetConfigInput{
        Key:     key,
        Default: "",
    })
    if err != nil {
        return "", err
    }

    // 2. 如果动态配置不存在，从静态配置获取
    if output.Value == "" {
        return g.Cfg().MustGet(ctx, key).String(), nil
    }

    return output.Value, nil
}
```

## 7. 最佳实践

### 7.1 配置分组规范

推荐按功能模块分组：
- `system` - 系统配置
- `payment` - 支付配置
- `notification` - 通知配置
- `security` - 安全配置
- `feature` - 功能开关

### 7.2 缓存优化

- **缓存时间**：根据配置变更频率设置缓存时间（推荐1-24小时）
- **缓存键名**：使用有意义的命名规范（如 `config:group:key`）
- **及时清除**：配置更新后立即清除相关缓存

### 7.3 安全考虑

- **敏感配置**：敏感信息应加密存储
- **权限控制**：配置管理需要适当的权限控制
- **审计日志**：记录配置变更的历史

### 7.4 性能优化

- **批量获取**：使用`GetConfigByGroup`减少数据库查询
- **懒加载**：只在需要时加载配置
- **预热机制**：应用启动时预加载常用配置

违反这些规则的代码将不会被接受！