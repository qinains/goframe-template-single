# GoFrame 测试模式

## 核心原则

- **测试隔离**：每个测试用例独立运行，使用事务回滚
- **覆盖率目标**：目标覆盖率80%以上
- **Mock使用**：只Mock外部依赖，保持简单性
- **数据清洁**：使用测试前缀标记测试数据

## 1. 单元测试结构

### 测试目录结构
```
test/
├── unit/                    # 单元测试
│   ├── logic/             # Logic层测试
│   │   ├── user_test.go
│   │   └── order_test.go
│   ├── service/           # Service层测试
│   │   └── user_test.go
│   └── controller/        # Controller层测试
│       └── user_test.go
├── integration/          # 集成测试
│   ├── api_test.go
│   └── database_test.go
└── testhelper/          # 测试辅助工具
    ├── database.go
    ├── factory.go
    └── mock.go
```

### Logic层测试示例
```go
// test/unit/logic/user/user_test.go
package user

import (
    "context"
    "testing"

    "github.com/gogf/gf/v2/test/gtest"
    "github.com/gogf/gf/v2/os/gtime"

    "项目名/internal/consts"
    "项目名/internal/dao"
    "项目名/internal/model"
    "项目名/test/testhelper"
)

func Test_sUser_Create(t *testing.T) {
    // 使用事务保证测试隔离
    ctx := testhelper.SetupTestDatabase(t)
    defer testhelper.RollbackTestDatabase(ctx, t)

    // 准备测试数据
    input := &model.CreateUserInput{
        Username: "testuser_001",
        Email:    "test001@example.com",
        Password: "password123",
        Nickname: "Test User",
    }

    // 执行测试
    s := New()
    output, err := s.Create(ctx, input)

    // 断言验证
    gtest.AssertNil(err)
    gtest.AssertNE(output.UserId, uint64(0))

    // 验证数据创建
    var entity *entity.User
    err = dao.User.Ctx(ctx).
        Where(do.User{Id: output.UserId}).
        Scan(&entity)
    gtest.AssertNil(err)
    gtest.AssertEQ(entity.Username, input.Username)
    gtest.AssertEQ(entity.Email, input.Email)
    gtest.AssertEQ(entity.Status, consts.UserStatusActive)
}

func Test_sUser_Create_DuplicateUsername(t *testing.T) {
    ctx := testhelper.SetupTestDatabase(t)
    defer testhelper.RollbackTestDatabase(ctx, t)

    // 创建第一个用户
    factory := testhelper.NewUserFactory()
    userDO := factory.CreateDO()

    _, err := dao.User.Ctx(ctx).Data(userDO).Insert()
    gtest.AssertNil(err)

    // 尝试创建相同用户名的用户
    input := &model.CreateUserInput{
        Username: userDO.Username,
        Email:    "different@example.com",
        Password: "password123",
    }

    s := New()
    _, err = s.Create(ctx, input)

    // 验证返回错误
    gtest.AssertNE(err, nil)
    gtest.AssertEQ(gerror.Code(err), errcode.UserDuplicate)
}

func Test_sUser_UpdatePassword(t *testing.T) {
    ctx := testhelper.SetupTestDatabase(t)
    defer testhelper.RollbackTestDatabase(ctx, t)

    // 创建测试用户
    factory := testhelper.NewUserFactory()
    userDO := factory.CreateDO()

    userId, err := dao.User.Ctx(ctx).Data(userDO).InsertAndGetId()
    gtest.AssertNil(err)

    // 测试密码更新
    s := New()
    err = s.UpdatePassword(ctx, &model.UpdatePasswordInput{
        UserId:      userId,
        OldPassword: "oldpassword",
        NewPassword: "newpassword123",
    })

    gtest.AssertNil(err)

    // 验证密码已更新
    var entity *entity.User
    err = dao.User.Ctx(ctx).
        Where(do.User{Id: userId}).
        Scan(&entity)
    gtest.AssertNil(err)
    gtest.AssertNE(entity.PasswordHash, userDO.PasswordHash)
}
```

### Service层测试（带Mock）
```go
// test/unit/service/user_test.go
package service

import (
    "context"
    "testing"
    "github.com/stretchr/testify/mock"
    "github.com/gogf/gf/v2/test/gtest"

    "项目名/internal/model"
    "项目名/internal/service"
    "项目名/test/mock"
)

func Test_sUserService_Login_Success(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        // 创建Mock依赖
        mockUserDAO := new(mock.UserDAO)
        mockUserDAO.On("GetByUsername", mock.Anything, "testuser").
            Return(&entity.User{
                Id:           1,
                Username:     "testuser",
                PasswordHash: "$2a$10$hashedpassword",
                Status:       consts.UserStatusActive,
            }, nil)

        mockConfigService := new(mock.ConfigService)
        mockConfigService.On("GetConfig", mock.Anything, mock.Anything).
            Return(&model.GetConfigOutput{
                Value: "true",
            }, nil)

        // 注入Mock
        s := New()
        s.dao = mockUserDAO
        s.config = mockConfigService

        // 执行测试
        input := &model.LoginInput{
            Username: "testuser",
            Password: "password123",
        }

        output, err := s.Login(context.Background(), input)

        // 验证结果
        gtest.AssertNil(err)
        gtest.AssertNE(output, nil)
        gtest.AssertEQ(output.Token, "generated_token")
        gtest.AssertEQ(output.User.Username, "testuser")

        // 验证Mock调用
        mockUserDAO.AssertCalled(t, "GetByUsername", "testuser")
        mockConfigService.AssertCalled(t, "GetConfig", "password_encryption_enabled")
    })
}

func Test_sUserService_Login_UserNotFound(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        // 创建Mock
        mockUserDAO := new(mock.UserDAO)
        mockUserDAO.On("GetByUsername", mock.Anything, "nonexistent").
            Return(nil, gerror.New("user not found"))

        s := New()
        s.dao = mockUserDAO

        // 执行测试
        input := &model.LoginInput{
            Username: "nonexistent",
            Password: "password",
        }

        output, err := s.Login(context.Background(), input)

        // 验证错误
        gtest.AssertNil(output)
        gtest.AssertNE(err, nil)
        gtest.AssertEQ(gerror.Code(err), errcode.UserNotFound)
    })
}
```

## 2. 集成测试

### API集成测试
```go
// test/integration/api_test.go
package integration

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/test/gtest"

    "项目名/api/v1"
)

func Test_User_API_Flow(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        s := g.Server()

        // 1. 创建用户
        createReq := v1.CreateUserReq{
            Username: "testuser_001",
            Email:    "test001@example.com",
            Password: "password123",
            Nickname: "Test User",
        }

        reqBody, _ := json.Marshal(createReq)
        req := httptest.NewRequest("POST", "/api/v1/user", bytes.NewReader(reqBody))
        req.Header.Set("Content-Type", "application/json")

        w := httptest.NewRecorder()
        s.ServeHTTP(w, req)
        gtest.AssertEQ(w.Code, http.StatusOK)

        var createRes v1.CreateUserRes
        err := json.Unmarshal(w.Body.Bytes(), &createRes)
        gtest.AssertNil(err)
        gtest.AssertGT(createRes.UserId, uint64(0))

        // 2. 获取用户信息
        req = httptest.NewRequest(
            "GET",
            fmt.Sprintf("/api/v1/user/%d", createRes.UserId),
            nil,
        )
        w = httptest.NewRecorder()
        s.ServeHTTP(w, req)
        gtest.AssertEQ(w.Code, http.StatusOK)

        var getRes v1.GetUserRes
        err = json.Unmarshal(w.Body.Bytes(), &getRes)
        gtest.AssertNil(err)
        gtest.AssertEQ(getRes.UserId, createRes.UserId)
        gtest.AssertEQ(getRes.Username, "testuser_001")

        // 3. 更新用户信息
        updateReq := v1.UpdateUserReq{
            Nickname: "Updated User",
            Avatar:   "http://example.com/avatar.jpg",
        }
        reqBody, _ = json.Marshal(updateReq)

        req = httptest.NewRequest(
            "PUT",
            fmt.Sprintf("/api/v1/user/%d", createRes.UserId),
            bytes.NewReader(reqBody),
        )
        req.Header.Set("Content-Type", "application/json")

        w = httptest.NewRecorder()
        s.ServeHTTP(w, req)
        gtest.AssertEQ(w.Code, http.StatusOK)

        // 4. 验证更新结果
        req = httptest.NewRequest(
            "GET",
            fmt.Sprintf("/api/v1/user/%d", createRes.UserId),
            nil,
        )
        w = httptest.NewRecorder()
        s.ServeHTTP(w, req)
        gtest.AssertEQ(w.Code, http.StatusOK)

        err = json.Unmarshal(w.Body.Bytes(), &getRes)
        gtest.AssertNil(err)
        gtest.AssertEQ(getRes.Nickname, "Updated User")
    })
}

func Test_User_API_LoginFlow(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        s := g.Server()

        // 先创建用户
        createReq := v1.CreateUserReq{
            Username: "testuser_login",
            Email:    "test_login@example.com",
            Password: "password123",
        }

        reqBody, _ := json.Marshal(createReq)
        req := httptest.NewRequest("POST", "/api/v1/user", bytes.NewReader(reqBody))
        req.Header.Set("Content-Type", "application/json")

        w := httptest.NewRecorder()
        s.ServeHTTP(w, req)

        // 登录测试
        loginReq := v1.LoginReq{
            Username: "testuser_login",
            Password: "password123",
        }

        reqBody, _ = json.Marshal(loginReq)
        req = httptest.NewRequest("POST", "/api/v1/login", bytes.NewReader(reqBody))
        req.Header.Set("Content-Type", "application/json")

        w = httptest.NewRecorder()
        s.ServeHTTP(w, req)
        gtest.AssertEQ(w.Code, http.StatusOK)

        var loginRes v1.LoginRes
        err := json.Unmarshal(w.Body.Bytes(), &loginRes)
        gtest.AssertNil(err)
        gtest.AssertNE(loginRes.Token, "")
        gtest.AssertEQ(loginRes.User.Username, "testuser_login")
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
    "time"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/test/gtest"
    "github.com/gogf/gf/v2/util/gconv"

    "项目名/internal/dao"
    "项目名/internal/consts"
)

func Test_Database_User_CRUD(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        ctx := context.Background()

        // 清理测试数据
        dao.User.Ctx(ctx).Where("username LIKE 'test_%'").Delete()

        // Create
        userId, err := dao.User.Ctx(ctx).
            Data(do.User{
                Username:     "test_create",
                Email:        "test@example.com",
                PasswordHash: "hashed_password",
                Status:       consts.UserStatusActive,
                CreatedAt:    gtime.Now(),
            }).
            InsertAndGetId()
        gtest.AssertNil(err)
        gtest.AssertGT(userId, uint64(0))

        // Read
        var entity *entity.User
        err = dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Scan(&entity)
        gtest.AssertNil(err)
        gtest.AssertEQ(entity.Username, "test_create")

        // Update
        _, err = dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Data(do.User{
                Nickname:  "Updated User",
                UpdatedAt: gtime.Now(),
            }).
            Update()
        gtest.AssertNil(err)

        // 验证更新
        err = dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Scan(&entity)
        gtest.AssertNil(err)
        gtest.AssertEQ(entity.Nickname, "Updated User")

        // Delete
        _, err = dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Delete()
        gtest.AssertNil(err)

        // 验证删除
        count, err := dao.User.Ctx(ctx).
            Where(do.User{Id: userId}).
            Count()
        gtest.AssertNil(err)
        gtest.AssertEQ(count, int64(0))
    })
}

func Test_Database_Transaction(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        ctx := context.Background()

        // 测试事务成功
        err := dao.User.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
            // 创建用户
            userId1, err := tx.Model("user").Data(do.User{
                Username: "test_tx_1",
                Email:    "test1@example.com",
                Status:   consts.UserStatusActive,
            }).InsertAndGetId()
            if err != nil {
                return err
            }

            // 创建用户档案
            _, err = tx.Model("user_profile").Data(do.UserProfile{
                UserId:    userId1,
                Bio:       "Test Bio",
                CreatedAt: gtime.Now(),
            }).Insert()
            if err != nil {
                return err
            }

            return nil
        })
        gtest.AssertNil(err)

        // 验证数据已创建
        var userCount int64
        userCount, err = dao.User.Ctx(ctx).
            Where("username LIKE 'test_tx_%'").
            Count()
        gtest.AssertNil(err)
        gtest.AssertEQ(userCount, int64(1))

        var profileCount int64
        profileCount, err = dao.UserProfile.Ctx(ctx).
            Count()
        gtest.AssertNil(err)
        gtest.AssertEQ(profileCount, int64(1))

        // 测试事务回滚
        err = dao.User.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
            // 创建用户
            userId2, err := tx.Model("user").Data(do.User{
                Username: "test_tx_2",
                Email:    "test2@example.com",
                Status:   consts.UserStatusActive,
            }).InsertAndGetId()
            if err != nil {
                return err
            }

            // 故意返回错误，触发回滚
            return gerror.New("transaction rollback test")
        })
        gtest.AssertNE(err, nil)

        // 验证回滚后数据不存在
        userCount, err = dao.User.Ctx(ctx).
            Where("username LIKE 'test_tx_2'").
            Count()
        gtest.AssertNil(err)
        gtest.AssertEQ(userCount, int64(0))
    })
}
```

## 3. 性能测试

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

func BenchmarkService_User_Get(b *testing.B) {
    ctx := context.Background()
    s := service.User()

    // 准备测试数据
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

func BenchmarkDAO_User_Insert(b *testing.B) {
    ctx := context.Background()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := dao.User.Ctx(ctx).Data(do.User{
            Username:     fmt.Sprintf("user_%d", i),
            Email:        fmt.Sprintf("user_%d@example.com", i),
            Status:       consts.UserStatusActive,
            CreatedAt:    gtime.Now(),
        }).Insert()
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkDAO_User_Query(b *testing.B) {
    ctx := context.Background()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        var users []*entity.User
        err := dao.User.Ctx(ctx).
            Where(do.User{Status: consts.UserStatusActive}).
            OrderDesc(dao.User.Columns().CreatedAt).
            Limit(10).
            Scan(&users)
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkController_User_JSON_Response(b *testing.B) {
    // 准备测试响应
    users := make([]*v1.UserInfo, 100)
    for i := 0; i < 100; i++ {
        users[i] = &v1.UserInfo{
            UserId:   uint64(i),
            Username: fmt.Sprintf("user_%d", i),
            Status:   consts.UserStatusActive,
        }
    }

    response := &v1.ListUserRes{
        Users: users,
        Total: 100,
    }

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := json.Marshal(response)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

## 4. Mock模式

### Mock对象示例
```go
// test/mock/user.go
package mock

import (
    "context"
    "github.com/stretchr/testify/mock"

    "项目名/internal/consts"
    "项目名/internal/model"
)

type MockUserService struct {
    mock.Mock
}

type MockConfigService struct {
    mock.Mock
}

type MockUserDAO struct {
    mock.Mock
}

// MockUserService方法
func (m *MockUserService) Create(ctx context.Context, in *model.CreateUserInput) (*model.CreateUserOutput, error) {
    args := m.Called(ctx, in)
    return args.Get(0).(*model.CreateUserOutput), args.Error(1)
}

func (m *MockUserService) Get(ctx context.Context, in *model.GetUserInput) (*model.GetUserOutput, error) {
    args := m.Called(ctx, in)
    return args.Get(0).(*model.GetUserOutput), args.Error(1)
}

func (m *MockUserService) Login(ctx context.Context, in *model.LoginInput) (*model.LoginOutput, error) {
    args := m.Called(ctx, in)
    return args.Get(0).(*model.LoginOutput), args.Error(1)
}

// MockUserDAO方法
func (m *MockUserDAO) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
    args := m.Called(ctx, username)
    return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserDAO) Insert(ctx context.Context, data interface{}) (sql.Result, error) {
    args := m.Called(ctx, data)
    return args.Get(0).(sql.Result), args.Error(1)
}

// MockConfigService方法
func (m *MockConfigService) GetConfig(ctx context.Context, in *model.GetConfigInput) (*model.GetConfigOutput, error) {
    args := m.Called(ctx, in)
    return args.Get(0).(*model.GetConfigOutput), args.Error(1)
}
```

## 5. 测试运行

### 运行命令
```bash
# 运行所有测试
go test ./...

# 运行指定包的测试
go test ./test/unit/logic/...
go test ./test/integration/...

# 运行单个测试文件
go test ./test/unit/logic/user_test.go

# 运行特定测试函数
go test -run Test_sUser_Create ./test/unit/logic/user_test.go

# 运行Benchmark测试
go test -bench=. ./test/benchmark/

# 生成测试覆盖率报告
go test -cover ./...
go test -coverprofile=coverage.out ./test/...
go tool cover -html=coverage.out -o coverage.html

# 运行测试并输出详细日志
go test -v ./test/unit/logic/

# 只运行失败的测试
go test -run TestFail ./...
```

## 6. 测试最佳实践

1. **测试数据管理**：
   - 使用工厂模式生成测试数据
   - 测试数据使用统一前缀（如：test_）
   - 测试后自动清理数据

2. **测试隔离**：
   - 每个测试用例独立运行
   - 使用事务回滚保持数据清洁
   - 不依赖测试用例的执行顺序

3. **断言清晰**：
   - 使用描述性的断言消息
   - 验证预期的错误和结果
   - 检查边界条件

4. **Mock使用**：
   - 只Mock外部依赖
   - 验证Mock的调用次数和参数
   - 保持Mock的简单性

5. **覆盖率目标**：
   - 核心业务逻辑100%覆盖
   - 整体项目80%以上覆盖
   - 跳过测试辅助代码

违反这些规则的代码将不会被接受！