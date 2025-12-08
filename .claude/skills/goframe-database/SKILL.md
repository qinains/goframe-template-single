---
name: goframe-database
description: GoFrame数据库操作专家，专注于DAO设计、查询优化和事务管理。基于项目实际架构，提供DAO层缓存、事务处理等最佳实践。
triggers:
  keywords:
    - "数据库"
    - "DAO"
    - "查询"
    - "事务"
    - "SQL"
    - "Model"
    - "Entity"
    - "数据库优化"
    - "缓存"
  file_patterns:
    - "internal/dao/*"
    - "internal/model/*"
    - "manifest/sql/*"
  intent_patterns:
    - "如何查询.*"
    - "优化数据库.*"
    - "数据库设计.*"
    - "事务处理.*"
    - "使用缓存.*"
enforcement_level: warn
---

# GoFrame 数据库操作指南

基于项目实际架构，提供GoFrame数据库操作的最佳实践。

## 项目数据库架构

### 分层结构
- **Entity层**: 数据库实体映射，对应表结构
- **DO层**: Data Object，用于灵活查询条件
- **DAO层**: 数据访问层，封装CRUD操作，支持缓存
- **Model层**: 业务模型，处理输入输出

### 核心特性
- DAO层内置缓存支持（.Cache方法）
- 自动事务管理
- 软删除支持（deleted_at）
- 审计字段（created_at、updated_at）
- 类型安全的字段定义

## DAO层设计模式

### 1. 基础DAO结构

```go
// internal/dao/user.go
package dao

import (
    "goframe-template-single/internal/dao/internal"
    "github.com/gogf/gf/v2/database/gdb"
    "github.com/gogf/gf/v2/frame/g"
)

type userDao struct {
    *internal.UserDao  // 嵌入自动生成的内部DAO
}

// internal/user_dao.go（自动生成）
type UserDao struct {
    table   string      // 表名
    group   string      // 分组
    columns UserColumns // 字段定义
    cache   *gdb.Cache   // 缓存实例
}

var (
    // UserDao 用户DAO实例
    UserDao = &userDao{
        internal.NewUserDao(),
    }
)

// Columns 字段常量（自动生成）
const (
    ColumnUserId      = "id"
    ColumnUsername    = "username"
    ColumnEmail       = "email"
    ColumnPhone       = "phone"
    ColumnStatus      = "status"
    ColumnCreatedAt   = "created_at"
    ColumnUpdatedAt   = "updated_at"
    ColumnDeletedAt   = "deleted_at"
)
```

### 2. 缓存使用模式

```go
// 单条记录缓存
func GetUserById(ctx context.Context, id uint64) (*entity.User, error) {
    var user *entity.User

    // 使用缓存，缓存1小时
    err := dao.User.Ctx(ctx).
        Cache(gdb.CacheOption{
            Name:     "user:" + gconv.String(id),
            Duration: time.Hour,
            Force:    false,  // 不强制刷新
        }).
        Where(dao.User.Columns().Id, id).
        Scan(&user)

    return user, err
}

// 列表缓存（短时间）
func GetActiveUsers(ctx context.Context, limit int) ([]*entity.User, error) {
    var users []*entity.User

    err := dao.User.Ctx(ctx).
        Cache(gdb.CacheOption{
            Name:     "users:active",
            Duration: time.Minute * 5,  // 列表缓存时间短一些
        }).
        Where(dao.User.Columns().Status, 1).
        Where(dao.User.Columns().DeletedAt, nil).
        Limit(limit).
        OrderDesc(dao.User.Columns().CreatedAt).
        Scan(&users)

    return users, err
}
```

### 3. 复杂查询示例

```go
// 分页查询带多条件筛选
func ListUsers(ctx context.Context, input *UserListInput) (*UserListOutput, error) {
    m := dao.User.Ctx(ctx)

    // 条件筛选
    if input.Username != "" {
        m = m.WhereLike(dao.User.Columns().Username, "%"+input.Username+"%")
    }
    if input.Email != "" {
        m = m.WhereLike(dao.User.Columns().Email, "%"+input.Email+"%")
    }
    if input.Status != -1 {
        m = m.Where(dao.User.Columns().Status, input.Status)
    }
    if input.StartTime != "" {
        m = m.WhereGE(dao.User.Columns().CreatedAt, input.StartTime)
    }
    if input.EndTime != "" {
        m = m.WhereLE(dao.User.Columns().CreatedAt, input.EndTime)
    }

    // 只查询未删除的记录
    m = m.Where(dao.User.Columns().DeletedAt, nil)

    // 获取总数
    total, err := m.Count()
    if err != nil {
        return nil, err
    }

    // 分页查询
    var users []*entity.User
    err = m.Page(input.Page, input.Size).
        Fields(dao.User.Columns().Id, dao.User.Columns().Username, dao.User.Columns().Email).
        OrderDesc(dao.User.Columns().CreatedAt).
        Scan(&users)

    if err != nil {
        return nil, err
    }

    return &UserListOutput{
        List:  users,
        Page:  input.Page,
        Size:  input.Size,
        Total: int(total),
    }, nil
}

// 统计查询
func GetUserStats(ctx context.Context) (*UserStats, error) {
    var stats UserStats

    // 使用原生SQL进行复杂统计
    sql := `
        SELECT
            COUNT(*) as total,
            COUNT(CASE WHEN status = 1 THEN 1 END) as active,
            COUNT(CASE WHEN status = 0 THEN 1 END) as inactive,
            COUNT(CASE WHEN created_at > ? THEN 1 END) as new_today
        FROM user
        WHERE deleted_at IS NULL
    `

    err := g.DB().GetCore().ScanStruct(
        ctx,
        &stats,
        sql,
        gtime.Now().Format("2006-01-02"),
    )

    return &stats, err
}
```

## 事务处理

### 1. 简单事务

```go
// 用户注册事务
func RegisterUser(ctx context.Context, input *UserRegisterInput) error {
    return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
        // 1. 创建用户
        userId, err := dao.User.Ctx(tx).Data(g.Map{
            "username": input.Username,
            "email":    input.Email,
            "password": gcrypto.EncodePassword(input.Password),
            "status":   1,
        }).InsertAndGetId()

        if err != nil {
            return err
        }

        // 2. 初始化用户配置
        _, err = dao.UserConfig.Ctx(tx).Data(g.Map{
            "user_id": userId,
            "key":     "theme",
            "value":   "light",
        }).Insert()

        if err != nil {
            return err
        }

        // 3. 发送欢迎邮件（异步）
        go sendWelcomeEmail(userId)

        return nil
    })
}
```

### 2. 嵌套事务

```go
// 创建订单事务（包含多个子事务）
func CreateOrder(ctx context.Context, input *CreateOrderInput) error {
    return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
        // 1. 创建订单主记录
        orderId, err := createOrderMain(ctx, tx, input)
        if err != nil {
            return err
        }

        // 2. 创建订单项（子事务）
        err = createOrderItems(ctx, tx, orderId, input.Items)
        if err != nil {
            return err
        }

        // 3. 扣减库存（调用库存服务）
        err = service.Product().ReduceStock(ctx, tx, input.Items)
        if err != nil {
            return err
        }

        // 4. 记录操作日志
        _, err = dao.OperationLog.Ctx(tx).Data(g.Map{
            "user_id":   input.UserId,
            "action":   "create_order",
            "target":   orderId,
            "content":  gjson.New(input).String(),
        }).Insert()

        return err
    })
}
```

### 3. 保存点（Savepoint）

```go
// 批量操作示例
func BatchProcessUsers(ctx context.Context, users []UserInput) error {
    return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
        successCount := 0

        for i, user := range users {
            // 每100条记录创建一个保存点
            if i%100 == 0 {
                err := tx.Savepoint("batch_" + gconv.String(i))
                if err != nil {
                    return err
                }
            }

            // 尝试处理用户
            err := processUser(ctx, tx, user)
            if err != nil {
                // 回滚到上一个保存点
                rollbackErr := tx.RollbackTo("batch_" + gconv.String(i/100*100))
                if rollbackErr != nil {
                    return rollbackErr
                }
                g.Log().Errorf(ctx, "处理用户失败: %v, 已回滚", err)
                continue
            }

            successCount++
        }

        g.Log().Infof(ctx, "批量处理完成，成功: %d/%d", successCount, len(users))
        return nil
    })
}
```

## 查询优化

### 1. 索引优化

```sql
-- 用户表索引
CREATE INDEX idx_user_status_created ON user(status, created_at);
CREATE INDEX idx_user_email ON user(email);
CREATE INDEX idx_user_username ON user(username);

-- 复合索引（注意字段顺序）
CREATE INDEX idx_order_user_status ON order(user_id, status, created_at);
```

### 2. 避免N+1查询

```go
// 错误示例：会产生N+1查询
func GetOrdersWithItemsBad(userId uint64) ([]*OrderInfo, error) {
    orders, err := dao.Order.Where("user_id", userId).All()
    if err != nil {
        return nil, err
    }

    var result []*OrderInfo
    for _, order := range orders {
        items, _ := dao.OrderItem.Where("order_id", order["id"]).All()
        result = append(result, &OrderInfo{
            Order: order,
            Items: items,
        })
    }
    return result, nil
}

// 正确示例：使用IN查询
func GetOrdersWithItemsGood(userId uint64) ([]*OrderInfo, error) {
    // 1. 获取订单列表
    orders, err := dao.Order.Where("user_id", userId).All()
    if err != nil {
        return nil, err
    }

    // 提取所有订单ID
    orderIds := make([]uint64, len(orders))
    for i, order := range orders {
        orderIds[i] = order["id"].Uint()
    }

    // 2. 一次性查询所有订单项
    itemsMap := make(map[uint64][]g.Map)
    if len(orderIds) > 0 {
        items, err := dao.OrderItem.Where("order_id IN(?)", orderIds).All()
        if err != nil {
            return nil, err
        }

        for _, item := range items {
            orderId := item["order_id"].Uint()
            itemsMap[orderId] = append(itemsMap[orderId], item)
        }
    }

    // 3. 组装结果
    var result []*OrderInfo
    for _, order := range orders {
        orderId := order["id"].Uint()
        result = append(result, &OrderInfo{
            Order: order,
            Items: itemsMap[orderId],
        })
    }

    return result, nil
}
```

### 3. 使用原生SQL优化

```go
// 复杂报表查询
func GetOrderReport(ctx context.Context, startDate, endDate string) (*OrderReport, error) {
    sql := `
        SELECT
            DATE(created_at) as date,
            COUNT(*) as order_count,
            SUM(total_amount) as total_amount,
            AVG(total_amount) as avg_amount
        FROM ` + dao.Order.Table() + `
        WHERE created_at BETWEEN ? AND ?
        AND status IN (2, 3)  -- 已支付、已完成
        AND deleted_at IS NULL
        GROUP BY DATE(created_at)
        ORDER BY date DESC
    `

    var report []*OrderReportItem
    err := g.DB().GetCore().ScanStructs(
        ctx,
        &report,
        sql,
        startDate,
        endDate,
    )

    if err != nil {
        return nil, err
    }

    return &OrderReport{
        Items: report,
        Start: startDate,
        End:   endDate,
    }, nil
}
```

## 缓存管理

### 1. DAO层缓存

```go
// 自动缓存模式
func GetProductWithCache(ctx context.Context, id uint64) (*entity.Product, error) {
    var product *entity.Product

    // 自动缓存1小时
    err := dao.Product.Ctx(ctx).
        Cache(gdb.CacheOption{
            Name:     "product:" + gconv.String(id),
            Duration: time.Hour,
        }).
        Where(dao.Product.Columns().Id, id).
        Scan(&product)

    return product, err
}

// 手动控制缓存
func UpdateProductAndClearCache(ctx context.Context, id uint64, data g.Map) error {
    // 1. 更新数据
    _, err := dao.Product.Ctx(ctx).
        Where(dao.User.Columns().Id, id).
        Data(data).
        Update()

    if err != nil {
        return err
    }

    // 2. 清除相关缓存
    g.DB().GetCore().ClearCache(ctx, dao.Product.Table())

    return nil
}
```

### 2. 查询结果缓存

```go
// 复杂查询缓存
func GetProductStats(ctx context.Context) (*ProductStats, error) {
    var stats ProductStats

    // 使用缓存6小时
    cacheKey := "product:stats:" + gtime.Now().Format("2006-01-02")

    err := g.DB().GetCore().Cache().
        SetOrGet(ctx, cacheKey, func() (interface{}, error) {
            // 查询逻辑
            sql := `
                SELECT
                    COUNT(*) as total,
                    COUNT(CASE WHEN status = 1 THEN 1 END) as active,
                    COUNT(CASE WHEN stock < 10 THEN 1 END) as low_stock,
                    AVG(price) as avg_price
                FROM product
                WHERE deleted_at IS NULL
            `

            var result ProductStats
            err := g.DB().GetCore().ScanStruct(ctx, &result, sql)
            return &result, err
        }, time.Hour*6)

    if err != nil {
        return nil, err
    }

    return stats.(*ProductStats), nil
}
```

## 软删除模式

### 1. 查询时自动过滤

```go
// 基础查询（自动过滤已删除）
func GetActiveUsers(ctx context.Context) ([]*entity.User, error) {
    var users []*entity.User

    err := dao.User.Ctx(ctx).
        Where(dao.User.Columns().DeletedAt, nil).  // 软删除条件
        All()

    return users, err
}

// 包含已删除的查询
func GetAllUsers(ctx context.Context) ([]*entity.User, error) {
    var users []*entity.User

    err := dao.User.Ctx(ctx).All()  // 不过滤deleted_at

    return users, err
}

// 只查询已删除的
func GetDeletedUsers(ctx context.Context) ([]*entity.User, error) {
    var users []*entity.User

    err := dao.User.Ctx(ctx).
        WhereNotNull(dao.User.Columns().DeletedAt).
        All()

    return users, err
}
```

### 2. 软删除操作

```go
// 软删除
func SoftDeleteUser(ctx context.Context, id uint64) error {
    _, err := dao.User.Ctx(ctx).
        Data(g.Map{
            "deleted_at": gtime.Now(),
        }).
        Where(dao.User.Columns().Id, id).
        Update()

    return err
}

// 恢复删除
func RestoreUser(ctx context.Context, id uint64) error {
    _, err := dao.User.Ctx(ctx).
        Data(g.Map{
            "deleted_at": nil,
        }).
        Where(dao.User.Columns().Id, id).
        Update()

    return err
}

// 硬删除
func HardDeleteUser(ctx context.Context, id uint64) error {
    _, err := dao.User.Ctx(ctx).
        Where(dao.User.Columns().Id, id).
        Delete()

    return err
}
```

## 数据迁移

### 1. 迁移文件结构

```sql
-- manifest/sql/migrations/001_create_user_table.sql
CREATE TABLE IF NOT EXISTS `user` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `username` varchar(50) NOT NULL COMMENT '用户名',
    `email` varchar(100) NOT NULL COMMENT '邮箱',
    `password` varchar(255) NOT NULL COMMENT '密码',
    `phone` varchar(20) DEFAULT NULL COMMENT '手机号',
    `avatar` varchar(500) DEFAULT NULL COMMENT '头像',
    `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0-禁用，1-启用',
    `last_login_at` datetime DEFAULT NULL COMMENT '最后登录时间',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` datetime DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`),
    UNIQUE KEY `uk_email` (`email`),
    KEY `idx_phone` (`phone`),
    KEY `idx_status_created` (`status`, `created_at`),
    KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';
```

### 2. 数据填充

```go
// internal/cmd/cmd_data.go
package cmd

import (
    "context"
    "goframe-template-single/internal/dao"
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/util/grand"
)

// InitData 初始化基础数据
func InitData(ctx context.Context) error {
    // 创建默认管理员
    _, err := dao.User.Ctx(ctx).Data(g.Map{
        "username": "admin",
        "email":    "admin@example.com",
        "password": gcrypto.EncodePassword("123456"),
        "status":   1,
    }).Insert()

    if err != nil {
        return err
    }

    // 创建测试用户
    users := make([]g.Map, 100)
    for i := 0; i < 100; i++ {
        users[i] = g.Map{
            "username": "user" + gconv.String(i),
            "email":    "user" + gconv.String(i) + "@example.com",
            "password": gcrypto.EncodePassword("123456"),
            "status":   1,
        }
    }

    _, err = dao.User.Ctx(ctx).Data(users).Batch(20).Insert()

    return err
}
```

## 最佳实践总结

### 1. 性能优化
- 合理使用索引，避免过多索引
- 复杂查询使用原生SQL
- 列表查询使用分页
- 避免N+1查询问题

### 2. 缓存策略
- 热点数据使用缓存
- 缓存时间根据数据更新频率设置
- 更新时及时清除相关缓存
- 使用分组缓存键管理

### 3. 事务使用
- 保持事务简短
- 避免在事务中执行外部调用
- 正确处理嵌套事务
- 合理使用保存点

### 4. 错误处理
- 数据库操作错误统一处理
- 记录详细错误日志
- 提供有意义的错误信息
- 区分业务错误和系统错误

### 5. 数据一致性
- 使用软删除保留数据
- 关联数据操作考虑事务
- 定期清理历史数据
- 重要操作记录审计日志