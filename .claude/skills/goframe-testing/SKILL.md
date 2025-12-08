---
name: goframe-testing
description: GoFrame测试专家，提供单元测试、接口测试和性能测试的最佳实践
triggers:
  keywords:
    - "测试"
    - "单元测试"
    - "API测试"
    - "性能测试"
    - "压力测试"
    - "覆盖率"
    - "mock"
    - "测试用例"
  file_patterns:
    - "*_test.go"
    - "test/*"
  intent_patterns:
    - "如何测试.*"
    - "编写测试.*"
    - "测试覆盖率.*"
    - "性能测试.*"
enforcement_level: warn
---

# GoFrame 测试技能

我精通GoFrame应用的测试方法，可以帮助您编写高质量、可维护的测试代码。

## 测试类型

### 1. 单元测试
- Logic层测试
- Service层测试
- DAO层测试
- 工具函数测试

### 2. 集成测试
- API接口测试
- 数据库集成测试
- 缓存集成测试
- 第三方服务集成测试

### 3. 性能测试
- 接口性能测试
- 数据库查询性能
- 并发测试
- 压力测试

## 使用场景

### 1. 生成测试用例
```
请为用户注册功能生成测试用例，需要测试：
- 正常注册流程
- 参数验证
- 用户名已存在
- 邮箱格式错误
- 密码强度验证
```

### 2. API测试
```
帮我编写商品列表API的测试：
- 正常查询
- 分页测试
- 条件筛选
- 参数验证
- 权限验证
```

### 3. 性能测试
```
我需要对订单创建接口进行压力测试：
- 模拟1000并发
- 测试响应时间
- 检查数据库连接池
- 监控系统资源
```

### 4. Mock测试
```
如何测试支付回调处理：
- Mock第三方支付接口
- 测试签名验证
- 模拟各种响应状态
- 验证事务处理
```

## 测试示例

### 1. Logic层测试

```go
// internal/logic/user/user_test.go
package user

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/gogf/gf/v2/test/testify/v2"
)

// Mock DAO
type MockUserDao struct {
    mock.Mock
}

func (m *MockUserDao) Get(ctx context.Context, id uint64) (*User, error) {
    args := m.Called(ctx, id)
    return args.Get(0).(*User), args.Error(1)
}

// Logic 测试
func TestUserLogic_Get(t *testing.T) {
    testdata.Cleanup(t, testdata.Config)

    // 创建测试数据
    user := &User{
        Id:   1,
        Name: "test",
    }

    // Mock DAO
    mockDao := new(MockUserDao)
    mockDao.On("Get", mock.Anything, uint64(1)).Return(user, nil)

    // 创建 Logic 实例
    logic := NewUserLogic(mockDao)

    // 执行测试
    result, err := logic.Get(context.Background(), 1)

    // 断言
    assert.NoError(t, err)
    assert.Equal(t, user.Name, result.Name)
    mockDao.AssertExpectations(t)
}

// 表格驱动测试
func TestUserLogic_Register(t *testing.T) {
    tests := []struct {
        name    string
        input   *RegisterReq
        wantErr bool
    }{
        {
            name: "正常注册",
            input: &RegisterReq{
                Name:     "test",
                Email:    "test@example.com",
                Password: "password123",
            },
            wantErr: false,
        },
        {
            name: "邮箱格式错误",
            input: &RegisterReq{
                Name:     "test",
                Email:    "invalid-email",
                Password: "password123",
            },
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            logic := NewUserLogic()
            _, err := logic.Register(context.Background(), tt.input)

            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

### 2. API接口测试

```go
// test/api/user_test.go
package api

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
    "github.com/stretchr/testify/assert"
)

// 准备测试环境
func prepareEnv(t *testing.T) *ghttp.Server {
    s := g.Server()
    s.Group("/api/v1", func(group *ghttp.RouterGroup) {
        group.Middleware(ghttp.MiddlewareHandlerResponse)
        user.NewV1().Route(group)
    })
    return s
}

// 测试用户列表API
func TestUserList(t *testing.T) {
    s := prepareEnv(t)
    defer s.Close()

    // 准备测试数据
    testdata.InitTestData()

    // 创建请求
    req := httptest.NewRequest("GET", "/api/v1/users?page=1&size=10", nil)
    w := httptest.NewRecorder()

    // 执行请求
    s.ServeHTTP(w, req)

    // 验证响应
    assert.Equal(t, http.StatusOK, w.Code)

    // 验证响应结构
    var response struct {
        Code    int         `json:"code"`
        Message string      `json:"message"`
        Data    interface{} `json:"data"`
    }

    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(t, err)
    assert.Equal(t, 0, response.Code)
}
```

### 3. 性能测试

```go
// test/performance/order_test.go
package performance

import (
    "context"
    "fmt"
    "runtime"
    "sync"
    "testing"
    "time"
)

// 并发测试订单创建
func BenchmarkCreateOrder(b *testing.B) {
    // 初始化
    initTestEnv()

    // 重置计时器
    b.ResetTimer()

    // 并发数
    concurrency := 100

    // 创建通道
    var wg sync.WaitGroup
    ch := make(chan struct{}, concurrency)

    // 执行基准测试
    for i := 0; i < b.N; i++ {
        ch <- struct{}{}
        wg.Add(1)

        go func() {
            defer wg.Done()
            defer func() { <-ch }()

            order := &Order{
                UserId:    1,
                ProductId: 1,
                Quantity:  1,
                Price:     100.00,
            }

            CreateOrder(context.Background(), order)
        }()
    }

    wg.Wait()
}

// 内存使用监控
func TestCreateOrder_Memory(t *testing.T) {
    // 记录初始内存
    var m1, m2 runtime.MemStats
    runtime.GC()
    runtime.ReadMemStats(&m1)

    // 执行操作
    for i := 0; i < 1000; i++ {
        order := &Order{
            UserId:    i,
            ProductId: 1,
            Quantity:  1,
            Price:     100.00,
        }

        CreateOrder(context.Background(), order)
    }

    // 强制GC并记录最终内存
    runtime.GC()
    runtime.ReadMemStats(&m2)

    // 打印内存使用
    fmt.Printf("内存分配: %d bytes\n", m2.TotalAlloc-m1.TotalAlloc)
    fmt.Printf("GC次数: %d\n", m2.NumGC-m1.NumGC)
}
```

### 4. Mock测试

```go
// test/mock/payment_test.go
package mock

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

// MockPaymentService 模拟支付服务
type MockPaymentService struct {
    mock.Mock
}

func (m *MockPaymentService) ProcessPayment(ctx context.Context, req *PaymentReq) (*PaymentResp, error) {
    args := m.Called(ctx, req)
    return args.Get(0).(*PaymentResp), args.Error(1)
}

// 测试支付回调
func TestPaymentCallback(t *testing.T) {
    // 创建 mock
    mockPayment := new(MockPaymentService)

    // 设置 mock 行为
    mockPayment.On("ProcessPayment", mock.Anything, mock.Anything).
        Return(&PaymentResp{
            Success: true,
            TxId:    "tx_123456",
        }, nil)

    // 测试成功回调
    callback := &PaymentCallback{
        Service: mockPayment,
    }

    resp, err := callback.Handle(context.Background(), &CallbackData{
        OrderId: "order_123",
        Status:  "success",
    })

    assert.NoError(t, err)
    assert.True(t, resp.Success)
    mockPayment.AssertExpectations(t)

    // 测试失败回调
    mockPayment.On("ProcessPayment", mock.Anything, mock.Anything).
        Return(nil, errors.New("payment failed"))

    _, err = callback.Handle(context.Background(), &CallbackData{
        OrderId: "order_456",
        Status:  "failed",
    })

    assert.Error(t, err)
}
```

## 测试工具推荐

### 1. 测试框架
- **GoFrame内置**: `github.com/gogf/gf/v2/test/gtest`
- **第三方**: `github.com/stretchr/testify`
- **Mock**: `github.com/golang/mock` 或 `github.com/stretchr/testify/mock`

### 2. 测试辅助工具
```go
// testutils/helper.go
package testutils

import (
    "testing"
    "github.com/gogf/gf/v2/test/testify/v2"
    "github.com/gogf/gf/v2/util/gconv"
)

// 创建测试数据库
func SetupTestDB(t *testing.T) *gdb.DB {
    testdata.Cleanup(t, testdata.Config)
    db := testdata.NewDB()
    return db
}

// 创建测试上下文
func NewTestContext() context.Context {
    ctx := context.Background()
    ctx = metadata.NewContext(ctx, metadata.New{"trace-id": "test-trace"})
    return ctx
}

// 比较结构体（忽略某些字段）
func AssertEqualIgnore(t *testing.T, expected, actual interface{}, ignoreFields ...string) {
    // 实现忽略某些字段的比较逻辑
}
```

### 3. 测试覆盖率
```bash
# 运行测试并生成覆盖率报告
go test -coverprofile=coverage.out ./...

# 查看覆盖率
go tool cover -html=coverage.out -o coverage.html

# 设置覆盖率阈值（CI中使用）
go test -coverprofile=coverage.out ./... && \
    go tool cover -func=coverage.out | \
    awk 'END {if ($NF < 80) {exit 1}}'
```

## 测试最佳实践

### 1. 命名规范
```go
// ✅ 好的命名
func TestUserService_GetUser(t *testing.T) {}
func TestUserService_CreateUser_InvalidEmail(t *testing.T) {}

// ❌ 避免的命名
func TestUser(t *testing.T) {}
func Test1(t *testing.T) {}
```

### 2. 测试结构
```go
func TestUserService(t *testing.T) {
    // 1. 准备 (Arrange)
    service := NewUserService()
    userId := uint64(1)

    // 2. 执行 (Act)
    user, err := service.GetUser(userId)

    // 3. 断言 (Assert)
    assert.NoError(t, err)
    assert.Equal(t, userId, user.Id)
}
```

### 3. 测试隔离
```go
func TestUserService(t *testing.T) {
    // 使用 testify/v2 自动清理
    testdata.Cleanup(t, testdata.Config)

    // 每个测试使用独立的数据
    testdata.Init(t, "users")
}
```

### 4. 并发测试
```go
func TestConcurrentCreate(t *testing.T) {
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            // 并发操作
            CreateOrder(id)
        }(i)
    }
    wg.Wait()
}
```

## CI/CD 集成

### GitHub Actions 配置
```yaml
name: Test
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v2

    - name: Setup Go
      uses: actions/setup-go@v2
      with:
        go-version: 1.19

    - name: Cache Go modules
      uses: actions/cache@v2
      with:
        path: ~/go/pkg/mod
        key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}

    - name: Run tests
      run: go test -v -race -coverprofile=coverage.out ./...

    - name: Upload coverage
      uses: codecov/codecov-action@v1
      with:
        file: ./coverage.out
```

## 常见问题

### 1. 数据库连接测试失败
- 使用测试数据库配置
- 使用事务回滚
- 使用 `testdata` 包

### 2. Mock 复杂对象
- 使用接口抽象
- 使用工厂模式
- 使用 builder 模式

### 3. 时间相关测试
- 使用固定时间
- Mock 时间函数
- 使用 `testify/v2` 的时间功能