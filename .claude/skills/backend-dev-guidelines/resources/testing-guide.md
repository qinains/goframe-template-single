# GoFrame 测试指南

## 核心原则

- **单元测试**：测试单个函数或方法
- **集成测试**：测试多个组件的协作
- **测试数据**：使用事务回滚保持数据清洁
- **Mock依赖**：使用接口和Mock对象隔离测试

## 1. 单元测试

### Service层测试
```go
// internal/logic/user/user_test.go
package user

import (
    "context"
    "testing"
    "github.com/gogf/gf/v2/test/gtest"
    "github.com/gogf/gf/v2/os/gtime"

    "项目名/internal/consts"
    "项目名/internal/dao"
    "项目名/internal/model"
)

func Test_sUser_Create(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        // 准备测试数据
        input := &model.CreateUserInput{
            Username: "testuser",
            Email:    "test@example.com",
            Password: "password123",
        }

        // 执行测试
        s := New()
        output, err := s.Create(context.Background(), input)

        // 断言
        t.AssertNil(err)
        t.AssertNE(output.UserId, uint64(0))

        // 验证数据
        var user *entity.User
        err = dao.User.Ctx(context.Background()).
            Where(do.User{Id: output.UserId}).
            Scan(&user)
        t.AssertNil(err)
        t.AssertEQ(user.Username, input.Username)
        t.AssertEQ(user.Email, input.Email)
        t.AssertEQ(user.Status, consts.UserStatusActive)
    })
}

func Test_sUser_Create_DuplicateUsername(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        // 创建第一个用户
        input := &model.CreateUserInput{
            Username: "testuser",
            Email:    "test1@example.com",
            Password: "password123",
        }
        s := New()
        _, err := s.Create(context.Background(), input)
        t.AssertNil(err)

        // 尝试创建相同用户名的用户
        input.Email = "test2@example.com"
        _, err = s.Create(context.Background(), input)
        t.AssertNE(err, nil)
        t.AssertEQ(gerror.Code(err), errcode.UserDuplicate)
    })
}

func Test_sUser_GetUserFromCache(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        // 准备测试
        ctx := context.Background()
        s := New()

        // 创建测试数据
        user := &entity.User{
            Id:       12345,
            Username: "testuser",
            Email:    "test@example.com",
            Status:   consts.UserStatusActive,
        }

        // 设置缓存
        cacheKey := fmt.Sprintf("user:info:%d", user.Id)
        err := g.Cache().Set(ctx, cacheKey, &model.GetUserOutput{
            UserId:   user.Id,
            Username: user.Username,
            Email:    user.Email,
        }, time.Hour)
        t.AssertNil(err)

        // 测试从缓存获取
        output := s.getUserFromCache(ctx, user.Id)
        t.AssertNE(output, nil)
        t.AssertEQ(output.Username, user.Username)
    })
}
```

### Controller层测试
```go
// test/controller/user_test.go
package test

import (
    "context"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
    "github.com/gogf/gf/v2/test/gtest"

    "项目名/api/v1"
    "项目名/internal/service"
)

func Test_User_Create(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        // 准备请求
        reqData := `{
            "username": "testuser",
            "email": "test@example.com",
            "password": "password123"
        }`

        req := httptest.NewRequest("POST", "/api/v1/user", strings.NewReader(reqData))
        req.Header.Set("Content-Type", "application/json")

        w := httptest.NewRecorder()

        // 创建请求上下文
        r := ghttp.NewRequest(&ghttp.Request{
            Request: req,
            Response: w,
        })

        ctx := context.Background()

        // 执行Controller方法
        c := &controller.ControllerV1{}
        res, err := c.CreateUser(ctx, &v1.CreateUserReq{
            Username: "testuser",
            Email:    "test@example.com",
            Password: "password123",
        })

        // 验证结果
        t.AssertNil(err)
        t.AssertNE(res, nil)
        t.AssertGT(res.UserId, uint64(0))
    })
}

func Test_User_Create_InvalidParameter(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        reqData := `{
            "username": "",
            "email": "invalid-email",
            "password": "123"
        }`

        req := httptest.NewRequest("POST", "/api/v1/user", strings.NewReader(reqData))
        req.Header.Set("Content-Type", "application/json")

        w := httptest.NewRecorder()
        r := ghttp.NewRequest(&ghttp.Request{
            Request: req,
            Response: w,
        })

        c := &controller.ControllerV1{}
        _, err := c.CreateUser(context.Background(), &v1.CreateUserReq{
            Username: "",
            Email:    "invalid-email",
            Password: "123",
        })

        // 应该返回验证错误
        t.AssertNE(err, nil)
    })
}
```

## 2. 集成测试

### API端到端测试
```go
// test/integration/api_test.go
package integration

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/test/gtest"

    "项目名/api/v1"
)

func Test_API_UserFlow(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        s := g.Server()

        // 1. 创建用户
        createReq := v1.CreateUserReq{
            Username: "testuser",
            Email:    "test@example.com",
            Password: "password123",
        }

        reqBody, _ := json.Marshal(createReq)
        req := httptest.NewRequest("POST", "/api/v1/user", bytes.NewReader(reqBody))
        req.Header.Set("Content-Type", "application/json")

        w := httptest.NewRecorder()
        s.ServeHTTP(w, req)
        t.AssertEQ(w.Code, http.StatusOK)

        var createRes v1.CreateUserRes
        err := json.Unmarshal(w.Body.Bytes(), &createRes)
        t.AssertNil(err)
        t.AssertGT(createRes.UserId, uint64(0))

        // 2. 获取用户信息
        getReq := httptest.NewRequest("GET", "/api/v1/user/"+gconv.String(createRes.UserId), nil)
        w = httptest.NewRecorder()
        s.ServeHTTP(w, getReq)
        t.AssertEQ(w.Code, http.StatusOK)

        var getRes v1.GetUserRes
        err = json.Unmarshal(w.Body.Bytes(), &getRes)
        t.AssertNil(err)
        t.AssertEQ(getRes.UserId, createRes.UserId)
        t.AssertEQ(getRes.Username, "testuser")

        // 3. 更新用户信息
        updateReq := v1.UpdateUserReq{
            Nickname: "Test User",
            Avatar:   "http://example.com/avatar.jpg",
        }
        reqBody, _ = json.Marshal(updateReq)

        req = httptest.NewRequest("PUT", "/api/v1/user/"+gconv.String(createRes.UserId), bytes.NewReader(reqBody))
        req.Header.Set("Content-Type", "application/json")

        w = httptest.NewRecorder()
        s.ServeHTTP(w, req)
        t.AssertEQ(w.Code, http.StatusOK)
    })
}
```

### 数据库集成测试
```go
// test/integration/database_test.go
package integration

import (
    "context"
    "testing"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/test/gtest"

    "项目名/internal/dao"
    "项目名/internal/consts"
)

func Test_Database_UserOperations(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        ctx := context.Background()

        // 清理测试数据
        dao.User.Ctx(ctx).Where("username LIKE 'test_%'").Delete()

        // 插入测试数据
        userId, err := dao.User.Ctx(ctx).
            Data(do.User{
                Username:     "test_user_001",
                Email:        "test001@example.com",
                PasswordHash: "hashed_password",
                Status:       consts.UserStatusActive,
                CreatedAt:    gtime.Now(),
            }).
            InsertAndGetId()
        t.AssertNil(err)
        t.AssertGT(userId, uint64(0))

        // 查询测试
        var entity *entity.User
        err = dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Scan(&entity)
        t.AssertNil(err)
        t.AssertEQ(entity.Username, "test_user_001")

        // 更新测试
        _, err = dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Data(do.User{
                Nickname:  "Test User",
                UpdatedAt: gtime.Now(),
            }).
            Update()
        t.AssertNil(err)

        // 验证更新
        err = dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Scan(&entity)
        t.AssertNil(err)
        t.AssertEQ(entity.Nickname, "Test User")

        // 删除测试
        _, err = dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Delete()
        t.AssertNil(err)

        // 验证删除
        count, err := dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Count()
        t.AssertNil(err)
        t.AssertEQ(count, int64(0))
    })
}
```

## 3. 测试工具和辅助函数

### 测试数据库初始化
```go
// test/testhelper/database.go
package testhelper

import (
    "context"
    "fmt"
    "testing"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/os/gtime"
)

// SetupTestDatabase 初始化测试数据库
func SetupTestDatabase(t *testing.T) context.Context {
    ctx := context.Background()

    // 获取数据库连接
    db := g.DB()

    // 开始事务
    tx, err := db.Begin(ctx)
    if err != nil {
        t.Fatalf("开始事务失败: %v", err)
    }

    // 设置测试上下文
    ctx = context.WithValue(ctx, "test_tx", tx)

    // 清理测试数据
    cleanupTestData(ctx, t)

    return ctx
}

// CleanupTestDatabase 清理测试数据库
func CleanupTestDatabase(ctx context.Context, t *testing.T) {
    tables := []string{
        "user_log",
        "user_profile",
        "user",
    }

    db := g.DB()
    for _, table := range tables {
        _, err := db.Exec(ctx, fmt.Sprintf("DELETE FROM %s WHERE username LIKE 'test_%%'", table))
        if err != nil {
            t.Logf("清理表 %s 失败: %v", table, err)
        }
    }
}

// RollbackTestDatabase 回滚测试事务
func RollbackTestDatabase(ctx context.Context, t *testing.T) {
    if tx, ok := ctx.Value("test_tx").(*gdb.TX); ok {
        if err := tx.Rollback(); err != nil {
            t.Logf("回滚事务失败: %v", err)
        }
    }
}
```

### 测试数据生成器
```go
// test/testhelper/factory.go
package testhelper

import (
    "time"

    "github.com/gogf/gf/v2/os/gtime"

    "项目名/internal/consts"
)

// UserFactory 用户数据工厂
type UserFactory struct {
    counter int
}

func NewUserFactory() *UserFactory {
    return &UserFactory{}
}

func (f *UserFactory) Create() *entity.User {
    f.counter++

    return &entity.User{
        Username:     fmt.Sprintf("testuser_%03d", f.counter),
        Email:        fmt.Sprintf("test%03d@example.com", f.counter),
        PasswordHash: "hashed_password",
        Nickname:     fmt.Sprintf("Test User %d", f.counter),
        Status:       consts.UserStatusActive,
        CreatedAt:    gtime.Now(),
        UpdatedAt:    gtime.Now(),
    }
}

func (f *UserFactory) CreateDO() *do.User {
    user := f.Create()

    return &do.User{
        Username:     user.Username,
        Email:        user.Email,
        PasswordHash: user.PasswordHash,
        Nickname:     user.Nickname,
        Status:       int(user.Status),
        CreatedAt:    user.CreatedAt,
        UpdatedAt:    user.UpdatedAt,
    }
}

// OrderFactory 订单数据工厂
type OrderFactory struct {
    counter int
}

func NewOrderFactory() *OrderFactory {
    return &OrderFactory{}
}

func (f *OrderFactory) Create() *entity.Order {
    f.counter++

    return &entity.Order{
        OrderNo:     fmt.Sprintf("ORD%010d", f.counter),
        UserId:      uint64(f.counter),
        TotalAmount: float64(f.counter) * 100,
        Status:      consts.OrderStatusPending,
        CreatedAt:   gtime.Now(),
        UpdatedAt:   gtime.Now(),
    }
}
```

## 4. 测试用例组织

### 测试目录结构
```
test/
├── integration/          # 集成测试
│   ├── api_test.go      # API集成测试
│   ├── database_test.go # 数据库集成测试
│   └── workflow_test.go # 业务流程测试
├── unit/                # 单元测试
│   ├── logic/           # Logic层单元测试
│   │   └── user_test.go
│   ├── service/         # Service层单元测试
│   │   └── user_test.go
│   └── controller/      # Controller层单元测试
│       └── user_test.go
└── testhelper/          # 测试辅助工具
    ├── database.go      # 数据库辅助函数
    ├── factory.go       # 测试数据工厂
    └── mock.go          # Mock对象
```

### 测试主函数
```go
// test/main_test.go
package test

import (
    "testing"

    "github.com/gogf/gf/v2/os/gcfg"
    "github.com/gogf/gf/v2/os/glog"
)

func TestMain(m *testing.M) {
    // 设置测试配置
    gcfg.SetFileName("config-test.yaml")

    // 设置日志级别
    glog.SetLevel("error")

    // 运行测试
    m.Run()
}
```

## 5. 性能测试

### Benchmark测试
```go
// test/benchmark/user_bench_test.go
package benchmark

import (
    "context"
    "testing"

    "github.com/gogf/gf/v2/frame/g"
    "项目名/internal/service"
)

func BenchmarkService_User_Create(b *testing.B) {
    ctx := context.Background()
    s := service.User()

    input := &model.CreateUserInput{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "password123",
    }

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := s.Create(ctx, input)
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkService_User_Get(b *testing.B) {
    ctx := context.Background()
    s := service.User()

    userId := uint64(1)

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := s.Get(ctx, &model.GetUserInput{
            UserId: userId,
        })
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

## 6. Mock测试

### Mock对象
```go
// test/mock/service.go
package mock

import (
    "context"

    "github.com/stretchr/testify/mock"
    "项目名/internal/model"
    "项目名/internal/service"
)

type MockUserService struct {
    mock.Mock
}

func (m *MockUserService) Create(ctx context.Context, in *model.CreateUserInput) (*model.CreateUserOutput, error) {
    args := m.Called(ctx, in)
    return args.Get(0).(*model.CreateUserOutput), args.Error(1)
}

func (m *MockUserService) Get(ctx context.Context, in *model.GetUserInput) (*model.GetUserOutput, error) {
    args := m.Called(ctx, in)
    return args.Get(0).(*model.GetUserOutput), args.Error(1)
}

// 使用Mock测试
func Test_Controller_CreateUser_WithMock(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        // 创建Mock对象
        mockService := new(MockUserService)
        mockService.On("Create", mock.Anything, mock.Anything).
            Return(&model.CreateUserOutput{UserId: 12345}, nil)

        // 替换服务
        service.RegisterUser(mockService)

        // 测试
        c := &controller.ControllerV1{}
        res, err := c.CreateUser(context.Background(), &v1.CreateUserReq{
            Username: "testuser",
            Email:    "test@example.com",
            Password: "password123",
        })

        // 验证
        mockService.AssertExpectations(t)
        t.AssertNil(err)
        t.AssertEQ(res.UserId, uint64(12345))
    })
}
```

## 7. 测试运行

### 运行所有测试
```bash
# 运行所有测试
go test ./...

# 运行指定包的测试
go test ./test/unit/...

# 运行单个测试文件
go test ./test/unit/logic/...

# 运行指定测试函数
go test -run Test_sUser_Create ./test/unit/logic/

# 运行Benchmark测试
go test -bench=. ./test/benchmark/

# 生成测试覆盖率报告
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 8. 最佳实践

1. **测试隔离**：
   - 每个测试用例独立运行
   - 使用事务回滚保持数据清洁
   - 不依赖测试用例的执行顺序

2. **测试数据**：
   - 使用工厂模式生成测试数据
   - 测试数据使用统一的前缀（如test_）
   - 及时清理测试数据

3. **断言清晰**：
   - 使用描述性的断言消息
   - 验证预期的错误和结果
   - 检查边界条件

4. **Mock使用**：
   - 只Mock外部依赖
   - 验证Mock的调用次数和参数
   - 保持Mock的简单性

5. **测试覆盖率**：
   - 目标覆盖率：80%以上
   - 重点测试业务逻辑
   - 忽略测试辅助代码

违反这些规则的代码将不会被接受！