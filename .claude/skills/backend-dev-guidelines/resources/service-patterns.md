# GoFrame Service层开发模式

## 核心原则

- **接口定义**：service包只定义接口（由GoFrame CLI生成和维护）
- **Logic实现**：logic包实现具体业务逻辑
- **依赖注入**：Logic层通过service包获取接口实例
- **注册机制**：Logic层实现后通过init()注册到service包
- **上下文传递**：所有方法第一个参数必须是 context.Context

## 1. Service接口结构

### Service接口由GoFrame CLI生成

```go
// internal/service/config.go
// 由GoFrame CLI自动生成和维护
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
```

### Auth服务接口示例

```go
// internal/service/auth.go
package service

import (
    "context"
    "goframe-template-single/internal/model"
    "goframe-template-single/internal/model/entity"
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
        // 管理功能
        CreateUser(ctx context.Context, username string, password string, email string, phone string, roleIds []uint64) (*entity.User, error)
        UpdateUser(ctx context.Context, userId uint64, username string, email string, phone string, roleIds []uint64) error
        DeleteUser(ctx context.Context, userId uint64) error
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
```

## 2. Logic层实现

### Logic层标准结构

```go
// internal/logic/config/config.go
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
    "github.com/gogf/gf/v2/os/gcache"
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

    // 如果配置不存在且提供默认值，返回默认值
    if configEntity == nil && in.Default != "" {
        return &model.GetConfigOutput{
            Key:   in.Key,
            Value: in.Default,
        }, nil
    }

    if configEntity == nil {
        return nil, errcode.New(ctx, errcode.ConfigNotFound)
    }

    return &model.GetConfigOutput{
        Id:        configEntity.Id,
        Key:       configEntity.Key,
        Value:     configEntity.Value,
        Group:     configEntity.Group,
        UpdatedAt: configEntity.UpdatedAt,
    }, nil
}

// GetConfigByGroup 根据组获取所有配置，减少数据库查询，并缓存
func (s *sConfig) GetConfigByGroup(ctx context.Context, in *model.GetConfigByGroupInput) (*model.GetConfigByGroupOutput, error) {
    if in.Group == "" {
        return nil, errcode.New(ctx, errcode.ConfigGroupEmpty)
    }

    // 构建缓存key
    cacheKey := fmt.Sprintf("config:group:%s", in.Group)

    // 查询配置组，使用30分钟缓存
    var configs []*entity.Config
    err := dao.Config.Ctx(ctx).
        Cache(gdb.CacheOption{
            Name:     cacheKey,
            Duration: time.Minute * 30, // 30分钟缓存
            Force:    false,
        }).
        Where(do.Config{
            Group:  in.Group,
            Status: consts.ConfigStatusEnabled,
        }).
        OrderAsc(dao.Config.Columns().SortOrder).
        Scan(&configs)

    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
    }

    // 转换为输出格式
    configOutputs := make([]*model.ConfigItem, len(configs))
    for i, config := range configs {
        configOutputs[i] = &model.ConfigItem{
            Key:   config.Key,
            Value: config.Value,
            Desc:  config.Description,
        }
    }

    return &model.GetConfigByGroupOutput{
        Group:   in.Group,
        Configs: configOutputs,
    }, nil
}

// SetConfig 设置配置值
func (s *sConfig) SetConfig(ctx context.Context, in *model.SetConfigInput) (*model.SetConfigOutput, error) {
    if in.Key == "" {
        return nil, errcode.New(ctx, errcode.ConfigKeyEmpty)
    }

    // 更新数据库
    result, err := dao.Config.Ctx(ctx).
        Where(do.Config{
            Key: in.Key,
        }).
        Data(do.Config{
            Value:      in.Value,
            UpdatedAt:  time.Now(),
        }).
        Update()
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
    }

    // 清除相关缓存
    // 清除单个配置缓存
    singleCacheKey := fmt.Sprintf("config:%s", in.Key)
    _, _ = gcache.Remove(ctx, singleCacheKey)

    // 获取配置信息以清除组缓存
    var config *entity.Config
    err = dao.Config.Ctx(ctx).
        Where(dao.Config.Columns().Key, in.Key).
        Scan(&config)
    if err == nil && config != nil && config.Group != "" {
        groupCacheKey := fmt.Sprintf("config:group:%s", config.Group)
        _, _ = gcache.Remove(ctx, groupCacheKey)
    }

    // 记录日志
    g.Log().Infof(ctx, "配置更新成功: key=%s, value=%s, affected=%d", in.Key, in.Value, result.RowsAffected)

    return &model.SetConfigOutput{
        Success: true,
        Message: "配置更新成功",
    }, nil
}

// DeleteConfig 删除配置
func (s *sConfig) DeleteConfig(ctx context.Context, in *model.DeleteConfigInput) (*model.DeleteConfigOutput, error) {
    if in.Key == "" {
        return nil, errcode.New(ctx, errcode.ConfigKeyEmpty)
    }

    // 先获取配置信息
    var config *entity.Config
    err := dao.Config.Ctx(ctx).
        Where(dao.Config.Columns().Key, in.Key).
        Scan(&config)
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
    }

    // 删除配置
    result, err := dao.Config.Ctx(ctx).
        Where(do.Config{
            Key: in.Key,
        }).
        Delete()
    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
    }

    // 清除相关缓存
    singleCacheKey := fmt.Sprintf("config:%s", in.Key)
    _, _ = gcache.Remove(ctx, singleCacheKey)

    if config != nil && config.Group != "" {
        groupCacheKey := fmt.Sprintf("config:group:%s", config.Group)
        _, _ = gcache.Remove(ctx, groupCacheKey)
    }

    return &model.DeleteConfigOutput{
        Success: true,
        Message: "配置删除成功",
    }, nil
}

// ClearConfigCache 清除配置缓存
func (s *sConfig) ClearConfigCache(ctx context.Context, in *model.ClearConfigCacheInput) (*model.ClearConfigCacheOutput, error) {
    var clearedCount int

    if in.Key != "" {
        // 清除单个配置缓存
        singleCacheKey := fmt.Sprintf("config:%s", in.Key)
        if _, err := gcache.Remove(ctx, singleCacheKey); err == nil {
            clearedCount++
        }
    }

    if in.Group != "" {
        // 清除整个组的缓存
        groupCacheKey := fmt.Sprintf("config:group:%s", in.Group)
        if _, err := gcache.Remove(ctx, groupCacheKey); err == nil {
            clearedCount++
        }
    }

    // 清除所有配置缓存
    if in.All {
        // 这里可以实现批量清除逻辑
        // 例如：通过维护的缓存key列表来清除
    }

    return &model.ClearConfigCacheOutput{
        ClearedCount: clearedCount,
        Message:      fmt.Sprintf("清除了 %d 个缓存项", clearedCount),
    }, nil
}
```

### 服务间调用示例

```go
// internal/logic/middleware/casbin.go

import (
    "context"
    "goframe-template-single/internal/model"
    "goframe-template-single/internal/service"
    "goframe-template-single/internal/utility/response"
    "slices"
    "strings"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
)

// Casbin 权限中间件实现
func (s *sMiddleware) Casbin(r *ghttp.Request) {
    ctx := r.Context()

    // 获取当前用户ID
    userId := service.Middleware().GetUserId(ctx)

    // 获取请求路径和方法
    path := r.URL.Path
    method := r.Method

    // 将用户ID转换为字符串作为主体
    subject := service.Auth().GetUserSubject(ctx, userId)

    // 检查权限
    if !checkPermission(ctx, subject, path, method) {
        response.Forbidden(r, "Permission denied")
        return
    }

    // 继续执行下一个中间件
    r.Middleware.Next()
}

// checkPermission 检查权限
func checkPermission(ctx context.Context, subject, object, action string) bool {
    // 获取Casbin服务
    casbinService := service.Casbin()
    if casbinService == nil {
        g.Log().Error(ctx, "Casbin service not available")
        return false
    }

    // 检查权限
    result, err := casbinService.CheckPermission(ctx, &model.CheckPermissionInput{
        Subject: subject,
        Object:  object,
        Action:  action,
    })

    if err != nil {
        g.Log().Errorf(ctx, "权限检查失败: %v", err)
        return false
    }

    return result.Allow
}
```

## 3. 事务处理

### 使用DAO层事务

```go
// internal/logic/order/order.go

import (
    "context"
    "fmt"
    "time"

    "goframe-template-single/internal/dao"
    "goframe-template-single/internal/logic/errcode"
    "goframe-template-single/internal/model"
    "goframe-template-single/internal/model/do"
    "goframe-template-single/internal/service"

    "github.com/gogf/gf/v2/database/gdb"
    "github.com/gogf/gf/v2/frame/g"
)

// CreateOrder 创建订单
func (s *sOrder) CreateOrder(ctx context.Context, in *model.CreateOrderInput) (*model.CreateOrderOutput, error) {
    var orderId uint64

    // 使用事务确保数据一致性
    err := dao.Order.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
        // 1. 验证用户状态
        // 注意：这里假设有service.User().GetStatus方法，实际项目中请根据实际情况调整
        // userStatus, err := service.User().GetStatus(ctx, in.UserId)
        // if err != nil {
        //     return err
        // }
        // if userStatus != consts.UserStatusActive {
        //     return errcode.New(ctx, errcode.UserDisabled)
        // }

        // 2. 创建订单
        orderData := do.Order{
            OrderNo:     s.generateOrderNo(),
            UserId:      in.UserId,
            TotalAmount: in.TotalAmount,
            Status:      consts.OrderStatusPending,
            CreatedAt:   time.Now(),
        }

        result, err := dao.Order.Ctx(ctx).Data(orderData).Insert()
        if err != nil {
            return errcode.New(ctx, errcode.CommonDatabaseError, err)
        }

        orderIdInt, err := result.LastInsertId()
        if err != nil {
            return errcode.New(ctx, errcode.CommonDatabaseError, err)
        }
        orderId = uint64(orderIdInt)

        // 3. 创建订单项
        for _, item := range in.Items {
            _, err = dao.OrderItem.Ctx(ctx).
                Data(do.OrderItem{
                    OrderId:   orderId,
                    ProductId: item.ProductId,
                    Quantity:  item.Quantity,
                    Price:     item.Price,
                    CreatedAt: time.Now(),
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

    return &model.CreateOrderOutput{
        OrderId:   orderId,
        OrderNo:   s.generateOrderNo(),
        CreatedAt: time.Now(),
    }, nil
}

// generateOrderNo 生成订单号
func (s *sOrder) generateOrderNo() string {
    return fmt.Sprintf("ORD%d%s", time.Now().Unix(), grand.S(4))
}
```

## 4. 缓存管理

### DAO层缓存和gcache结合使用

```go
// GetProductWithCache 获取产品信息（双重缓存）
func (s *sProduct) GetProductWithCache(ctx context.Context, productId uint64) (*entity.Product, error) {
    var product *entity.Product

    // 1. 先尝试从gcache获取
    cacheKey := fmt.Sprintf("product:id:%d", productId)
    if value, err := gcache.Get(ctx, cacheKey); err == nil && value != nil {
        if p, ok := value.(*entity.Product); ok {
            return p, nil
        }
    }

    // 2. 使用DAO层缓存
    err := dao.Product.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour * 2,  // 产品缓存2小时
        Name:     cacheKey,
    }).Where(dao.Product.Columns().Id, productId).
        Scan(&product)

    if err != nil {
        return nil, errcode.New(ctx, errcode.CommonDatabaseError, err)
    }

    // 3. 将结果存入gcache
    if product != nil {
        gcache.Set(ctx, cacheKey, product, time.Hour)
    }

    return product, nil
}

// InvalidateProductCache 清除产品缓存
func (s *sProduct) InvalidateProductCache(ctx context.Context, productId uint64) error {
    cacheKey := fmt.Sprintf("product:id:%d", productId)

    // 清除gcache中的缓存
    _, err := gcache.Remove(ctx, cacheKey)

    // 注意：DAO层缓存会在下次查询时自动失效
    // 如果需要立即失效，可以使用Force: true强制刷新

    return err
}
```

## 5. 异步处理

### Goroutine异步任务

```go
// ProcessOrderAsync 异步处理订单
func (s *sOrder) ProcessOrderAsync(ctx context.Context, orderId uint64) error {
    // 创建独立的context，避免父context取消影响
    asyncCtx := context.Background()

    go func() {
        defer func() {
            if r := recover(); r != nil {
                g.Log().Errorf(asyncCtx, "异步处理订单panic: %v", r)
            }
        }()

        // 设置超时
        timeoutCtx, cancel := context.WithTimeout(asyncCtx, time.Minute*30)
        defer cancel()

        // 处理订单
        if err := s.processOrder(timeoutCtx, orderId); err != nil {
            g.Log().Errorf(asyncCtx, "异步处理订单失败: orderId=%d, error=%v", orderId, err)

            // 发送错误通知（如果有通知服务）
            // service.Notification().SendErrorNotification(asyncCtx, &model.SendErrorNotificationInput{
            //     Title:   "订单处理失败",
            //     Content: fmt.Sprintf("订单ID: %d, 错误: %s", orderId, err.Error()),
            //     Level:   "error",
            // })
        }
    }()

    return nil
}
```

## 6. 最佳实践

1. **不要编辑Service接口**：service包的接口文件由GoFrame CLI生成和维护
2. **Logic层实现**：logic包实现具体业务逻辑，通过init()注册
3. **使用DAO缓存**：优先使用dao.Ctx(ctx).Cache()进行缓存
4. **gcache辅助**：手动缓存管理使用gcache包
5. **错误处理**：统一使用errcode包创建错误
6. **服务调用**：通过service.Xxx()获取服务实例
7. **事务边界**：在Logic层使用DAO的Transaction方法
8. **上下文传递**：所有方法第一个参数必须是context.Context

违反这些规则的代码将不会被接受！