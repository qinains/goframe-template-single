# GoFrame 缓存策略指南

## 核心原则

- **DAO层缓存**：使用 dao.Ctx(ctx).Cache() 添加缓存
- **缓存穿透保护**：使用空值缓存防止恶意查询
- **缓存雪崩防护**：设置随机过期时间
- **缓存一致性**：更新数据时注意缓存失效
- **性能监控**：监控缓存命中率和性能

## 1. GoFrame DAO层缓存

### 基础缓存使用

```go
// 使用Cache选项
import (
    "github.com/gogf/gf/v2/database/gdb"
    "time"
)

// 基础缓存查询
err := dao.User.Ctx(ctx).Cache(gdb.CacheOption{
    Duration: time.Hour,        // 缓存时间
    Name:     "user:1001",      // 缓存键名
    Force:    false,            // 是否强制刷新
}).Where(dao.User.Columns().Id, 1001).Scan(&user)

// 带标签的缓存
err := dao.Config.Ctx(ctx).Cache(gdb.CacheOption{
    Duration: time.Hour * 24,
    Name:     "config:group:" + groupName,
    Tag:      []string{"config", "group:" + groupName}, // 缓存标签
}).Where("group", groupName).All(&configs)
```

### 实际项目示例

```go
// internal/logic/auth/auth.go

// 从数据库验证客户端凭据并获取客户端信息（带缓存）
var client *entity.Oauth2Client
err = dao.Oauth2Client.Ctx(ctx).Cache(gdb.CacheOption{
    Duration: time.Hour,
    Name:     "oauth2_client:" + in.ClientId + "_" + in.ClientSecret,
    Force:    false,
}).Where(dao.Oauth2Client.Columns().ClientId, in.ClientId).
    Where(dao.Oauth2Client.Columns().ClientSecret, in.ClientSecret).
    Scan(&client)
```

## 2. 缓存模式实现

### 基础查询缓存

```go
// internal/logic/user/user.go

// GetUserById 获取用户（带缓存）
func (s *sUser) GetUserById(ctx context.Context, userId uint64) (*entity.User, error) {
    var user *entity.User

    // 使用DAO层缓存
    err := dao.User.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour,
        Name:     "user:by_id:" + gconv.String(userId),
    }).Where(dao.User.Columns().Id, userId).
        Scan(&user)

    if err != nil {
        return nil, err
    }

    return user, nil
}

// GetUserByUsername 通过用户名获取（带缓存）
func (s *sUser) GetUserByUsername(ctx context.Context, username string) (*entity.User, error) {
    var user *entity.User

    err := dao.User.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour,
        Name:     "user:by_username:" + username,
    }).Where(dao.User.Columns().Username, username).
        Scan(&user)

    return user, err
}
```

### 列表缓存

```go
// GetActiveUsers 获取活跃用户列表（带缓存）
func (s *sUser) GetActiveUsers(ctx context.Context, page, size int) ([]*entity.User, int64, error) {
    // 缓存键包含分页信息
    cacheKey := fmt.Sprintf("users:active:page:%d:size:%d", page, size)

    // 查询总数（不缓存）
    total, err := dao.User.Ctx(ctx).
        Where(dao.User.Columns().Status, consts.UserStatusActive).
        Count()
    if err != nil {
        return nil, 0, err
    }

    // 查询列表（缓存）
    var users []*entity.User
    err = dao.User.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Minute * 30,  // 列表缓存时间短一些
        Name:     cacheKey,
    }).Where(dao.User.Columns().Status, consts.UserStatusActive).
        Page(page, size).
        OrderDesc(dao.User.Columns().CreatedAt).
        Scan(&users)

    return users, total, err
}
```

### 配置缓存

```go
// internal/logic/config/config.go

// GetConfig 获取配置（带缓存）
func (s *sConfig) GetConfig(ctx context.Context, key string) (string, error) {
    var config *entity.Config

    // 配置通常缓存较长时间
    err := dao.Config.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour * 24,  // 24小时
        Name:     "config:key:" + key,
        Tag:      []string{"config"}, // 用于批量清除
    }).Where(dao.Config.Columns().Key, key).
        Scan(&config)

    if err != nil {
        return "", err
    }

    if config == nil {
        return "", nil
    }

    return config.Value, nil
}

// GetConfigGroup 获取配置组（带缓存）
func (s *sConfig) GetConfigGroup(ctx context.Context, group string) (map[string]string, error) {
    var configs []*entity.Config

    err := dao.Config.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour * 12,
        Name:     "config:group:" + group,
        Tag:      []string{"config", "group:" + group},
    }).Where(dao.Config.Columns().Group, group).
        OrderAsc(dao.Config.Columns().SortOrder).
        Scan(&configs)

    if err != nil {
        return nil, err
    }

    result := make(map[string]string)
    for _, config := range configs {
        result[config.Key] = config.Value
    }

    return result, nil
}
```

## 3. 缓存失效策略

### 使用标签清除缓存

```go
// UpdateConfig 更新配置并清除相关缓存
func (s *sConfig) UpdateConfig(ctx context.Context, key, value string) error {
    // 1. 更新数据库
    _, err := dao.Config.Ctx(ctx).
        Where(dao.Config.Columns().Key, key).
        Data(g.Map{
            "value":      value,
            "updated_at": time.Now(),
        }).
        Update()
    if err != nil {
        return err
    }

    // 2. 清除相关缓存
    // 清除config表的所有缓存
    g.DB().GetCore().ClearCache(ctx, dao.Config.Table())

    // 3. 清除特定的gcache缓存
    gcache.Remove(ctx, "config:key:"+key)

    // 4. 获取配置信息以清除其他相关缓存
    var config *entity.Config
    err = dao.Config.Ctx(ctx).
        Where(dao.Config.Columns().Key, key).
        Scan(&config)
    if err == nil && config != nil && config.Group != "" {
        gcache.Remove(ctx, "config:group:"+config.Group)
    }

    return nil
}

// ClearConfigCache 清除所有配置缓存
func (s *sConfig) ClearConfigCache(ctx context.Context) error {
    return g.DB().GetCore().ClearCache(ctx, dao.Config.Table())
}
```

### 手动清除缓存

```go
// InvalidateUserCache 清除用户相关缓存
func (s *sUser) InvalidateUserCache(ctx context.Context, userId uint64) error {
    // 清除user表的所有缓存
    err := g.DB().GetCore().ClearCache(ctx, dao.User.Table())
    if err != nil {
        return err
    }

    // 如果需要更精确的缓存控制，可以配合gcache使用
    // 清除特定用户ID的缓存
    gcache.Remove(ctx, "user:by_id:"+gconv.String(userId))

    // 获取用户信息以清除其他相关缓存
    user, err := dao.User.Ctx(ctx).
        Where(dao.User.Columns().Id, userId).
        Scan()
    if err != nil || user == nil {
        return err
    }

    // 清除用户名缓存
    if user.Username != "" {
        gcache.Remove(ctx, "user:by_username:"+user.Username)
    }

    return nil
}

// ClearAllUserCache 清除所有用户相关缓存
func (s *sUser) ClearAllUserCache(ctx context.Context) error {
    // 清除user表的所有缓存
    return g.DB().GetCore().ClearCache(ctx, dao.User.Table())
}
```

## 4. 高级缓存策略

### 缓存穿透保护

```go
// GetUserSafe 安全获取用户（防止缓存穿透）
func (s *sUser) GetUserSafe(ctx context.Context, userId uint64) (*entity.User, error) {
    var user *entity.User

    // 1. 先尝试从gcache获取（快速缓存）
    if value, err := gcache.Get(ctx, "user:by_id:"+gconv.String(userId)); err == nil && value != nil {
        if value == "NULL" {
            // 缓存的是空值，说明用户不存在
            return nil, nil
        }
        if u, ok := value.(*entity.User); ok {
            return u, nil
        }
    }

    // 2. 使用DAO层缓存查询（数据库缓存）
    err := dao.User.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour,
        Name:     "user:by_id:" + gconv.String(userId),
    }).Where(dao.User.Columns().Id, userId).
        Scan(&user)

    if err != nil {
        return nil, err
    }

    // 3. 缓存命中直接返回
    if user != nil {
        return user, nil
    }

    // 4. 缓存未命中，查询数据库
    err = dao.User.Ctx(ctx).
        Where(dao.User.Columns().Id, userId).
        Scan(&user)
    if err != nil {
        return nil, err
    }

    // 5. 设置空值缓存防止穿透
    if user == nil {
        // 缓存空值，较短时间
        gcache.Set(ctx, "user:by_id:"+gconv.String(userId), "NULL", time.Minute*5)
    } else {
        // 缓存实际数据到gcache
        gcache.Set(ctx, "user:by_id:"+gconv.String(userId), user, time.Hour)
    }

    return user, nil
}
```

### 缓存预热

```go
// internal/logic/cache/warmup.go

// WarmupCache 预热缓存
func (s *sWarmup) WarmupCache(ctx context.Context) error {
    g.Log().Infof(ctx, "开始缓存预热...")

    // 1. 预热系统配置
    err := s.warmupConfigs(ctx)
    if err != nil {
        g.Log().Warningf(ctx, "预热配置失败: %v", err)
    }

    // 2. 预热热点用户
    err = s.warmupHotUsers(ctx)
    if err != nil {
        g.Log().Warningf(ctx, "预热用户失败: %v", err)
    }

    // 3. 预热权限数据
    err = s.warmupPermissions(ctx)
    if err != nil {
        g.Log().Warningf(ctx, "预热权限失败: %v", err)
    }

    g.Log().Infof(ctx, "缓存预热完成")
    return nil
}

// warmupConfigs 预热配置
func (s *sWarmup) warmupConfigs(ctx context.Context) error {
    // 获取所有配置并缓存
    _, err := dao.Config.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour * 24,
        Name:     "config:all",
        Tag:      []string{"config"},
    }).All()

    return err
}

// warmupHotUsers 预热热点用户
func (s *sWarmup) warmupHotUsers(ctx context.Context) error {
    // 获取最近活跃的用户ID
    var userIds []uint64
    err := dao.User.Ctx(ctx).
        Fields("id").
        Where("last_login_at > ?", time.Now().AddDate(0, 0, -7)).
        OrderDesc("last_login_at").
        Limit(1000).
        Array(&userIds)
    if err != nil {
        return err
    }

    // 批量加载到缓存
    for _, userId := range userIds {
        _, _ = dao.User.Ctx(ctx).Cache(gdb.CacheOption{
            Duration: time.Hour,
            Name:     "user:by_id:" + gconv.String(userId),
        }).Where(dao.User.Columns().Id, userId).Scan()
    }

    return nil
}
```

### 缓存更新策略

```go
// UpdateUserWithCache 更新用户并智能更新缓存
func (s *sUser) UpdateUserWithCache(ctx context.Context, userId uint64, updateData map[string]interface{}) error {
    // 1. 更新数据库
    _, err := dao.User.Ctx(ctx).
        Where(dao.User.Columns().Id, userId).
        Data(updateData).
        Update()
    if err != nil {
        return err
    }

    // 2. 获取更新后的数据
    var user *entity.User
    err = dao.User.Ctx(ctx).
        Where(dao.User.Columns().Id, userId).
        Scan(&user)
    if err != nil {
        return err
    }

    // 3. 更新所有相关缓存
    if user != nil {
        // 更新基础信息缓存
        gcache.Set(ctx, "user:by_id:"+gconv.String(userId), user, time.Hour)

        // 更新用户名缓存
        if user.Username != "" {
            gcache.Set(ctx, "user:by_username:"+user.Username, user, time.Hour)
        }

        // 清除列表缓存（因为数据已变更）
        gcache.Clear(ctx, gcache.ClearOption{
            Pattern: "users:*",
        })
    }

    return nil
}
```

## 5. 缓存性能优化

### 批量操作缓存

```go
// GetUsersBatch 批量获取用户（优化缓存）
func (s *sUser) GetUsersBatch(ctx context.Context, userIds []uint64) (map[uint64]*entity.User, error) {
    if len(userIds) == 0 {
        return make(map[uint64]*entity.User), nil
    }

    result := make(map[uint64]*entity.User)
    var uncachedIds []uint64

    // 1. 尝试从缓存批量获取
    for _, userId := range userIds {
        var user *entity.User
        err := dao.User.Ctx(ctx).Cache(gdb.CacheOption{
            Duration: time.Hour,
            Name:     "user:by_id:" + gconv.String(userId),
        }).Where(dao.User.Columns().Id, userId).
            Scan(&user)

        if err != nil {
            return nil, err
        }

        if user != nil {
            result[userId] = user
        } else {
            uncachedIds = append(uncachedIds, userId)
        }
    }

    // 2. 批量查询未缓存的用户
    if len(uncachedIds) > 0 {
        var users []*entity.User
        err := dao.User.Ctx(ctx).
            WhereIn(dao.User.Columns().Id, uncachedIds).
            Scan(&users)
        if err != nil {
            return nil, err
        }

        // 3. 将查询结果写入缓存
        for _, user := range users {
            result[user.Id] = user
            gcache.Set(ctx, "user:by_id:"+gconv.String(user.Id), user, time.Hour)
        }

        // 4. 对不存在的用户设置空值缓存
        for _, userId := range uncachedIds {
            if _, ok := result[userId]; !ok {
                gcache.Set(ctx, "user:by_id:"+gconv.String(userId), "NULL", time.Minute*5)
            }
        }
    }

    return result, nil
}
```

### 缓存压缩

```go
// GetLargeData 获取大数据（启用压缩）
func (s *sService) GetLargeData(ctx context.Context, id string) ([]byte, error) {
    var data []byte

    // 启用压缩的缓存
    err := dao.LargeData.Ctx(ctx).Cache(gdb.CacheOption{
        Duration: time.Hour * 2,
        Name:     "large_data:" + id,
        // GoFrame会自动压缩大数据
    }).Where("id", id).
        Value("data").
        Scan(&data)

    return data, err
}
```

## 6. 缓存监控

### 缓存命中率监控

```go
// internal/logic/cache/monitor.go

type CacheStats struct {
    HitCount   int64
    MissCount  int64
    SetCount   int64
    ErrorCount int64
}

var stats = &CacheStats{}

// MonitorDAOGet 监控DAO查询
func MonitorDAOGet(ctx context.Context, cacheName string, err error, hit bool) {
    atomic.AddInt64(&stats.SetCount, 1)

    if err != nil {
        atomic.AddInt64(&stats.ErrorCount, 1)
        return
    }

    if hit {
        atomic.AddInt64(&stats.HitCount, 1)
    } else {
        atomic.AddInt64(&stats.MissCount, 1)
    }
}

// GetHitRate 获取命中率
func (s *CacheStats) GetHitRate() float64 {
    total := s.HitCount + s.MissCount
    if total == 0 {
        return 0
    }
    return float64(s.HitCount) / float64(total) * 100
}
```

## 7. 最佳实践

### 1. 缓存键命名规范

- 使用冒号分隔层级：`user:by_id:1001`
- 包含版本号：`config:v2:app_name`
- 避免特殊字符

### 2. 缓存时间设置

- 配置数据：长时间缓存（小时到天）
- 用户数据：中等时间（分钟到小时）
- 列表数据：短时间（秒到分钟）
- 实时数据：不缓存或极短时间

### 3. 缓存一致性

- 更新数据后及时更新/清除缓存
- 使用事务保证数据一致性
- 考虑缓存延迟

### 4. 性能优化

- 合理使用批量查询
- 避免缓存大对象
- 监控缓存命中率

违反这些规则的代码将不会被接受！