# GoFrame DAO操作模式

## 核心原则

- **类型安全**：禁止硬编码字符串和 map[string]interface{}
- **统一模式**：所有数据库操作必须使用 dao.Table 方法
- **上下文传播**：每个操作必须包含 .Ctx(ctx)

## 1. 事务处理

```go
// ✅ 正确：使用 dao.Table.Transaction
err := dao.User.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
    if err = dao.User.Ctx(ctx).Save(userInfo); err != nil {
        return err
    }
    if err = dao.UserDetail.Ctx(ctx).Save(userDetail); err != nil {
        return err
    }
    if err = service.Order().Create(ctx, order); err != nil {
        return err
    }
    return nil
})

// ❌ 错误：禁止使用 g.DB().Transaction
err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
    return nil
})
```

## 2. 查询操作

### 单条记录查询
```go
// ✅ 正确：使用 Entity 结构体
var entity *entity.User
err := dao.User.Ctx(ctx).
    Where(do.User{Id: userId}).
    Scan(&entity)

// ✅ 正确：使用 Columns() 引用字段
err := dao.User.Ctx(ctx).
    Where(dao.User.Columns().Id, userId).
    Where(dao.User.Columns().Status, consts.UserStatusActive).
    Scan(&entity)

// ❌ 错误：禁止使用 map
var result map[string]interface{}
err := dao.User.Ctx(ctx).Scan(&result)
```

### 多条记录查询
```go
// ✅ 正确：查询列表
var entities []*entity.User
err := dao.User.Ctx(ctx).
    Where(do.User{Status: consts.UserStatusActive}).
    OrderDesc(dao.User.Columns().CreatedAt).
    Scan(&entities)

// ✅ 正确：分页查询
var entities []*entity.User
var total int
err := dao.User.Ctx(ctx).
    Where(do.User{Status: consts.UserStatusActive}).
    Page(page, size). // page 从 1 开始
    OrderDesc(dao.User.Columns().CreatedAt).
    ScanAndCount(&entities, &total, false)
```

## 3. 写入操作

```go
// ✅ 正确：使用 DO 结构体
_, err := dao.User.Ctx(ctx).
    Data(do.User{
        Username:     username,
        Email:        email,
        Status:       consts.UserStatusActive,
        CreatedAt:    gtime.Now(),
    }).
    Insert()

// ✅ 正确：更新操作
_, err := dao.User.Ctx(ctx).
    Where(do.User{Id: userId}).
    Data(do.User{
        Status:    consts.UserStatusInactive,
        UpdatedAt: gtime.Now(),
    }).
    Update()

// ❌ 错误：禁止使用 g.Map
_, err := dao.User.Ctx(ctx).
    Data(g.Map{
        "username": username,
        "status":   "active",
    }).
    Insert()
```

## 4. JOIN操作

```go
// ✅ 正确：使用表别名和前缀
var entities []*entity.UserWithProfile
err := dao.User.Ctx(ctx).
    As("u").
    LeftJoin(dao.UserProfile.Table(), "p", "u."+dao.User.Columns().Id+"="+"p."+dao.UserProfile.Columns().UserId).
    WherePrefix("u", dao.User.Columns().Status, consts.UserStatusActive).
    FieldsPrefix("u", "*").
    FieldsPrefix("p", dao.UserProfile.Columns().Avatar).
    Scan(&entities)

// ❌ 错误：硬编码表名和字段名
err := dao.User.Ctx(ctx).
    InnerJoin("user_profile p", "p.user_id = u.id").
    Where("u.status", 1).
    Fields("u.*, p.avatar").
    Scan(&entities)
```

## 5. 缓存策略

```go
// ✅ 正确：关键查询添加缓存
err := dao.Config.Ctx(ctx).
    Cache(gdb.CacheOption{
        Name:     fmt.Sprintf("config_%s", configKey),
        Duration: 2 * time.Hour, // 0=永不过期，-1=清空缓存
        Force:    false,
    }).
    Where(do.Config{
        Key:    configKey,
        Status: consts.ConfigStatusActive,
    }).
    Scan(&config)

// ❌ 错误：关键查询未缓存
err := dao.Config.Ctx(ctx).
    Where(do.Config{Key: configKey}).
    Scan(&config)
```

## 6. 复杂查询

### Handler模式
```go
// ✅ 正确：使用Handler处理动态条件
m := dao.User.Ctx(ctx)
m = m.Where(do.User{Status: consts.UserStatusActive})

if keyword != "" {
    m = m.WhereLike(dao.User.Columns().Username, "%"+keyword+"%")
}

if startTime != nil && endTime != nil {
    m = m.WhereBetween(dao.User.Columns().CreatedAt, startTime, endTime)
}

err := m.Page(page, size).Scan(&entities)
```

### 条件构建
```go
// ✅ 正确：组合条件
err := dao.Order.Ctx(ctx).
    Where(do.Order{
        UserId: userId,
        Status: consts.OrderStatusPending,
    }).
    WhereGT(dao.Order.Columns().CreatedAt, time.Now().AddDate(0, -1, 0)).
    WhereIn(dao.Order.Columns().Type, []string{"online", "offline"}).
    Scan(&entities)
```

## 7. 配置表查询

```go
// ✅ 正确：使用常量引用配置键
err := dao.Config.Ctx(ctx).
    Where(dao.Config.Columns().Key, consts.ConfigKeyCasbinEnableLog).
    Where(dao.Config.Columns().Status, consts.ConfigStatusActive).
    Scan(&config)

// ✅ 正确：批量查询配置
var configs []*entity.Config
err := dao.Config.Ctx(ctx).
    WhereIn(dao.Config.Columns().Key, []string{
        consts.ConfigKeyCasbinEnableLog,
        consts.ConfigKeyCasbinModelConfig,
        consts.ConfigKeyCasbinEnableEnforce,
    }).
    Where(dao.Config.Columns().Status, consts.ConfigStatusActive).
    Scan(&configs)

// ❌ 错误：硬编码配置键
err := dao.Config.Ctx(ctx).
    Where("key", "casbin.enable_log").
    Scan(&config)
```

## 8. 强制规则总结

1. **禁止硬编码字段名**：必须使用 `dao.Table.Columns().FieldName`
2. **禁止使用Map**：数据库操作必须使用 DO/Entity 结构体
3. **必须传递Context**：所有操作必须包含 `.Ctx(ctx)`
4. **必须使用事务**：使用 `dao.Table.Transaction()` 而不是 `g.DB().Transaction()`
5. **必须实现缓存**：关键查询必须实现缓存策略
6. **必须使用前缀**：JOIN操作必须使用 `WherePrefix()`、`FieldsPrefix()`
7. **必须使用Page**：分页必须使用 `Page()` 方法

违反这些规则的代码将不会被接受！