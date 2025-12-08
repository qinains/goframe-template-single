# GoFrame DAO层最佳实践

基于项目实际架构的DAO层开发指南。

## 项目DAO架构特点

### 1. 自动生成的DAO结构
项目使用GoFrame CLI自动生成DAO代码，结构如下：

```go
// internal/dao/user.go（手动编写的外部DAO）
package dao

import (
    "goframe-template-single/internal/dao/internal"
)

type userDao struct {
    *internal.UserDao  // 嵌入自动生成的内部DAO
}

var (
    UserDao = &userDao{
        internal.NewUserDao(),
    }
)

// Columns 访问字段常量
func (d *UserDao) Columns() internal.UserColumns {
    return internal.UserColumns
}
```

```go
// internal/dao/internal/user_dao.go（自动生成）
type UserDao struct {
    table   string           // 表名
    group   string           // 分组名
    columns UserColumns      // 字段定义
    handlers []gdb.Handler    // 处理器链
}

type UserColumns struct {
    Id        string
    Username  string
    Email     string
    Phone     string
    Password  string
    Status    string
    CreatedAt string
    UpdatedAt string
    DeletedAt string
}

// 字段常量
const (
    ColumnId        = "id"
    ColumnUsername  = "username"
    ColumnEmail     = "email"
    ColumnPhone     = "phone"
    ColumnPassword  = "password"
    ColumnStatus    = "status"
    ColumnCreatedAt = "created_at"
    ColumnUpdatedAt = "updated_at"
    ColumnDeletedAt = "deleted_at"
)
```

## DAO使用最佳实践

### 1. 缓存使用

项目使用GoFrame内置的DAO层缓存机制：

```go
// 单条记录缓存
func GetUserById(ctx context.Context, id uint64) (*entity.User, error) {
    var user *entity.User

    // 使用缓存，1小时有效期
    err := dao.User.Ctx(ctx).
        Cache(gdb.CacheOption{
            Name:     "user:" + gconv.String(id),
            Duration: time.Hour,
            Force:    false,  // 不强制刷新缓存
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
            Name:     "users:active:" + gconv.String(limit),
            Duration: time.Minute * 5,  // 列表缓存时间短一些
        }).
        Where(dao.User.Columns().Status, 1).
        Where(dao.User.Columns().DeletedAt, nil).
        Limit(limit).
        OrderDesc(dao.User.Columns().CreatedAt).
        Scan(&users)

    return users, err
}

// 清除缓存
func ClearUserCache(ctx context.Context, id uint64) {
    // 清除整个表的缓存
    g.DB().GetCore().ClearCache(ctx, dao.User.Table())

    // 或者只清除特定用户的缓存
    // g.Cache().Remove(ctx, "user:"+gconv.String(id))
}
```

### 2. 软删除模式

项目使用deleted_at字段实现软删除：

```go
// 获取活跃用户（默认行为，自动过滤已删除）
func GetActiveUsers(ctx context.Context) ([]*entity.User, error) {
    var users []*entity.User

    // 默认查询会自动过滤deleted_at不为null的记录
    err := dao.User.Ctx(ctx).
        Where(dao.User.Columns().Status, 1).
        OrderDesc(dao.User.Columns().CreatedAt).
        Scan(&users)

    return users, err
}

// 获取所有用户（包括已删除）
func GetAllUsers(ctx context.Context) ([]*entity.User, error) {
    var users []*entity.User

    // 不过滤deleted_at
    err := dao.User.Ctx(ctx).
        All()

    return users, err
}

// 只获取已删除的用户
func GetDeletedUsers(ctx context.Context) ([]*entity.User, error) {
    var users []*entity.User

    err := dao.User.Ctx(ctx).
        WhereNotNull(dao.User.Columns().DeletedAt).
        Scan(&users)

    return users, err
}

// 软删除操作
func SoftDeleteUser(ctx context.Context, id uint64) error {
    _, err := dao.User.Ctx(ctx).
        Data(g.Map{
            dao.User.Columns().DeletedAt: gtime.Now(),
        }).
        Where(dao.User.Columns().Id, id).
        Update()

    return err
}

// 恢复软删除
func RestoreUser(ctx context.Context, id uint64) error {
    _, err := dao.User.Ctx(ctx).
        Data(g.Map{
            dao.User.Columns().DeletedAt: nil,
        }).
        Where(dao.User.Columns().Id, id).
        Update()

    return err
}
```

### 3. 复杂查询示例

```go
// 分页查询带条件筛选
func ListUsers(ctx context.Context, input *UserListInput) (*UserListOutput, error) {
    m := dao.User.Ctx(ctx)

    // 动态添加条件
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

    // 自动过滤已删除的记录（由DAO默认处理）
    // m = m.Where(dao.User.Columns().DeletedAt, nil)

    // 获取总数
    total, err := m.Count()
    if err != nil {
        return nil, err
    }

    // 分页查询
    var users []*entity.User
    err = m.Page(input.Page, input.Size).
        OrderDesc(dao.User.Columns().CreatedAt).
        Scan(&users)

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

    // 使用Count聚合
    totalCount, _ := dao.User.Ctx(ctx).Count()
    stats.Total = totalCount

    // 按状态分组统计
    statusStats, err := dao.User.Ctx(ctx).
        Fields(dao.User.Columns().Status).
        Group(dao.User.Columns().Status).
        Array()

    if err != nil {
        return nil, err
    }

    // 解析统计结果
    for _, item := range statusStats {
        status := item[dao.User.Columns().Status].Int()
        count := item["COUNT(*)"].Int()

        switch status {
        case 0:
            stats.InactiveCount = count
        case 1:
            stats.ActiveCount = count
        }
    }

    return &stats, nil
}
```

### 4. 事务处理

```go
// 在Logic层使用事务
func (s *sUserService) UpdateProfile(ctx context.Context, input *UpdateProfileInput) error {
    return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
        // 1. 更新用户基本信息
        _, err := dao.User.Ctx(tx).
            Data(g.Map{
                dao.User.Columns().Nickname: input.Nickname,
                dao.User.Columns().Avatar:   input.Avatar,
            }).
            Where(dao.User.Columns().Id, input.UserId).
            Update()

        if err != nil {
            return err
        }

        // 2. 如果有用户详情，更新详情
        if input.Bio != "" || input.Phone != "" {
            updateData := g.Map{}
            if input.Bio != "" {
                updateData[dao.UserProfile.Columns().Bio] = input.Bio
            }
            if input.Phone != "" {
                updateData[dao.UserProfile.Columns().Phone] = input.Phone
            }
            updateData[dao.UserProfile.Columns().UpdatedAt] = gtime.Now()

            _, err = dao.UserProfile.Ctx(tx).
                Data(updateData).
                Where(dao.UserProfile.Columns().UserId, input.UserId).
                Update()

            if err != nil {
                return err
            }
        }

        // 3. 记录操作日志
        _, err = dao.OperationLog.Ctx(tx).
            Data(g.Map{
                dao.OperationLog.Columns().UserId:   input.UserId,
                dao.OperationLog.Columns().Action:   "update_profile",
                dao.OperationLog.Columns().Content:  gjson.New(input).String(),
                dao.OperationLog.Columns().CreatedAt: gtime.Now(),
            }).
            Insert()

        return err
    })
}
```

### 5. 关联查询

```go
// 用户及其订单信息
func GetUserWithOrders(ctx context.Context, userId uint64) (*UserWithOrders, error) {
    var user *entity.User

    // 1. 查询用户信息
    err := dao.User.Ctx(ctx).
        Where(dao.User.Columns().Id, userId).
        Scan(&user)

    if err != nil {
        return nil, err
    }

    // 2. 查询用户的订单
    var orders []*entity.Order
    err = dao.Order.Ctx(ctx).
        Where(dao.Order.Columns().UserId, userId).
        OrderDesc(dao.Order.Columns().CreatedAt).
        Scan(&orders)

    if err != nil {
        return nil, err
    }

    return &UserWithOrders{
        User:   user,
        Orders: orders,
    }, nil
}

// 统计查询（使用原生SQL优化性能）
func GetUserOrderSummary(ctx context.Context, userId uint64) (*OrderSummary, error) {
    var summary OrderSummary

    sql := `
        SELECT
            COUNT(*) as total_orders,
            SUM(CASE WHEN status = 2 THEN amount ELSE 0 END) as paid_amount,
            MAX(amount) as max_order_amount,
            AVG(amount) as avg_order_amount
        FROM ` + dao.Order.Table() + `
        WHERE user_id = ?
        AND deleted_at IS NULL
    `

    err := g.DB().GetCore().ScanStruct(ctx, &summary, sql, userId)

    return &summary, err
}
```

### 6. 性能优化技巧

```go
// 1. 批量操作优化
func BatchCreateUsers(ctx context.Context, users []*entity.User) error {
    // 使用批量插入
    _, err := g.DB().Model(dao.User.Table()).
        Ctx(ctx).
        Data(users).
        Batch(100).  // 每100条为一批
        Insert()

    return err
}

// 2. 只查询需要的字段
func GetUserIds(ctx context.Context, limit int) ([]uint64, error) {
    var ids []uint64

    err := dao.User.Ctx(ctx).
        Fields(dao.User.Columns().Id).
        Limit(limit).
        OrderDesc(dao.User.Columns().Id).
        Array(&ids)

    return ids, err
}

// 3. 使用索引优化查询
func GetUsersByPhonePattern(ctx context.Context, pattern string) ([]*entity.User, error) {
    var users []*entity.User

    // 使用LIKE前缀索引（如果phone字段有索引）
    err := dao.User.Ctx(ctx).
        WhereLike(dao.User.Columns().Phone, pattern+"%").
        Scan(&users)

    return users, err
}

// 4. 避免N+1查询
func GetUsersWithProfiles(ctx context.Context, userIds []uint64) (map[uint64]*UserWithProfile, error) {
    // 1. 批量查询用户
    var users []*entity.User
    err := dao.User.Ctx(ctx).
        WhereIn(dao.User.Columns().Id, userIds).
        Scan(&users)

    if err != nil {
        return nil, err
    }

    // 2. 提取所有用户ID
    userMap := make(map[uint64]*entity.User)
    for _, user := range users {
        userMap[user.Id] = user
    }

    // 3. 批量查询用户详情
    var profiles []*entity.UserProfile
    err = dao.UserProfile.Ctx(ctx).
        WhereIn(dao.UserProfile.Columns().UserId, userIds).
        Scan(&profiles)

    if err != nil {
        return nil, err
    }

    // 4. 组装结果
    profileMap := make(map[uint64]*entity.UserProfile)
    for _, profile := range profiles {
        profileMap[profile.UserId] = profile
    }

    result := make(map[uint64]*UserWithProfile)
    for userId, user := range userMap {
        result[userId] = &UserWithProfile{
            User:    user,
            Profile: profileMap[userId],
        }
    }

    return result, nil
}
```

### 7. DO模型使用

```go
// 使用DO模型进行灵活查询
func SearchUsers(ctx context.Context, criteria *SearchCriteria) ([]*entity.User, error) {
    // 创建DO模型
    var do do.User

    // 动态设置查询条件
    if criteria.Username != "" {
        do.Username = criteria.Username + "%"
    }
    if criteria.Status != "" {
        do.Status = criteria.Status
    }
    if criteria.MinCreatedAt != "" {
        do.CreatedAt = gdb.Map{
            ">=": criteria.MinCreatedAt,
        }
    }

    var users []*entity.User
    err := dao.User.Ctx(ctx).
        Where(do).
        OrderDesc(dao.User.Columns().CreatedAt).
        Scan(&users)

    return users, err
}

// 原生SQL查询复杂报表
func GetUserReport(ctx context.Context, startDate, endDate string) (*UserReport, error) {
    var report []*UserReportItem

    sql := `
        SELECT
            DATE(created_at) as date,
            COUNT(*) as new_users,
            COUNT(CASE WHEN status = 1 THEN 1 END) as active_users,
            COUNT(CASE WHEN status = 0 THEN 1 END) as inactive_users
        FROM ` + dao.User.Table() + `
        WHERE created_at BETWEEN ? AND ?
        GROUP BY DATE(created_at)
        ORDER BY date DESC
    `

    err := g.DB().GetCore().ScanStructs(ctx, &report, sql, startDate, endDate)

    if err != nil {
        return nil, err
    }

    return &UserReport{
        Items: report,
        Start: startDate,
        End:   endDate,
    }, nil
}
```

## 最佳实践总结

### 1. 使用自动生成的DAO
- 不要手动编辑 `internal/dao/internal/` 下的文件
- 外部DAO只添加业务方法
- 使用 `dao.User` 访问DAO实例

### 2. 缓存策略
- 热点数据使用DAO层缓存
- 合理设置缓存时间
- 更新时及时清除相关缓存
- 使用 `g.DB().GetCore().ClearCache()` 清除表级缓存

### 3. 查询优化
- 使用 `Fields()` 指定需要的字段
- 避免不必要的关联查询
- 批量操作使用 `Batch()` 方法
- 复杂查询考虑使用原生SQL

### 4. 软删除处理
- 默认查询自动过滤已删除记录
- 使用 `WhereNull()` 和 `WhereNotNull()` 处理软删除
- 物理删除需要明确调用

### 5. 事务管理
- 在Logic层处理事务
- 保持事务简短
- 正确处理错误和回滚

### 6. 性能考虑
- 合理使用索引
- 批量操作优于循环单条操作
- 列表查询使用分页
- 避免大结果集查询

### 7. 错误处理
- 返回原始错误让上层处理
- 在Logic层统一处理错误转换
- 记录关键操作的错误日志