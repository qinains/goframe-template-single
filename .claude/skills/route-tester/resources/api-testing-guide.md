# GoFrame API测试指南

## 核心原则

- **完整流程测试**：测试从请求到响应的完整流程
- **认证测试**：包含JWT认证和权限验证测试
- **错误场景测试**：测试各种错误情况的处理
- **参数验证测试**：验证参数验证规则
- **国际化测试**：验证多语言响应

## 1. API测试框架

### 测试基础设施
```go
// test/testhelper/api_test.go
package testhelper

import (
    "bytes"
    "context"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"

    "项目名/api/v1"
    "项目名/internal/consts"
)

// APITester 提供API测试的基础功能
type APITester struct {
    server *ghttp.Server
    token  string
}

func NewAPITester() *APITester {
    s := g.Server()
    return &APITester{
        server: s,
    }
}

// Request 发送HTTP请求
func (t *APITester) Request(method, path string, body interface{}, headers map[string]string) (*http.Response, error) {
    var reqBody []byte
    var err error

    if body != nil {
        reqBody, err = json.Marshal(body)
        if err != nil {
            return nil, err
        }
    }

    req := httptest.NewRequest(method, path, bytes.NewReader(reqBody))
    if headers != nil {
        for k, v := range headers {
            req.Header.Set(k, v)
        }
    }

    w := httptest.NewRecorder()
    t.server.ServeHTTP(w, req)

    return w.Result(), nil
}

// Login 执行登录并获取token
func (t *APITester) Login(username, password string) error {
    loginReq := &v1.LoginReq{
        Username: username,
        Password: password,
    }

    resp, err := t.Request("POST", "/api/v1/login", loginReq, nil)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return gerror.Newf("登录失败，状态码: %d", resp.StatusCode)
    }

    var loginRes v1.LoginRes
    if err := json.NewDecoder(resp.Body).Decode(&loginRes); err != nil {
        return err
    }

    if loginRes.Token == "" {
        return gerror.New("登录失败：未获取到token")
    }

    t.token = loginRes.Token
    return nil
}

// AuthRequest 发送带认证的请求
func (t *APITester) AuthRequest(method, path string, body interface{}) (*http.Response, error) {
    headers := map[string]string{
        "Authorization": "Bearer " + t.token,
    }
    return t.Request(method, path, body, headers)
}
```

## 2. 用户管理API测试

### 创建用户测试
```go
// test/integration/user_api_test.go
package integration

import (
    "encoding/json"
    "net/http"
    "testing"

    "github.com/gogf/gf/v2/test/gtest"

    "项目名/api/v1"
    "项目名/test/testhelper"
)

func Test_CreateUser_Success(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 测试数据
    req := &v1.CreateUserReq{
        Username: "testuser_001",
        Email:    "test001@example.com",
        Password: "password123",
        Nickname: "Test User",
    }

    // 发送请求
    resp, err := tester.Request("POST", "/api/v1/user", req, nil)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    // 验证响应
    gtest.AssertEQ(resp.StatusCode, http.StatusOK)

    var res v1.CreateUserRes
    err = json.NewDecoder(resp.Body).Decode(&res)
    gtest.AssertNil(err)
    gtest.AssertGT(res.UserId, uint64(0))

    // 验证用户创建成功
    getResp, err := tester.AuthRequest("GET", "/api/v1/user/"+gconv.String(res.UserId), nil)
    gtest.AssertNil(err)
    defer getResp.Body.Close()

    gtest.AssertEQ(getResp.StatusCode, http.StatusOK)

    var getRes v1.GetUserRes
    err = json.NewDecoder(getResp.Body).Decode(&getRes)
    gtest.AssertNil(err)
    gtest.AssertEQ(getRes.Username, "testuser_001")
}

func Test_CreateUser_InvalidEmail(t *testing.T) {
    tester := testhelper.NewAPITester()

    req := &v1.CreateUserReq{
        Username: "testuser",
        Email:    "invalid-email",
        Password: "password123",
    }

    resp, err := tester.Request("POST", "/api/v1/user", req, nil)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusBadRequest)

    // 验证错误响应格式
    var errorRes v1.ErrorRes
    err = json.NewDecoder(resp.Body).Decode(&errorRes)
    gtest.AssertNil(err)
    gtest.AssertNE(errorRes.Code, 0)
    gtest.AssertNE(errorRes.Msg, nil)
}

func Test_CreateUser_DuplicateUsername(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 先创建一个用户
    req1 := &v1.CreateUserReq{
        Username: "duplicate_user",
        Email:    "user1@example.com",
        Password: "password123",
    }

    resp1, err := tester.Request("POST", "/api/v1/user", req1, nil)
    gtest.AssertNil(err)
    defer resp1.Body.Close()
    gtest.AssertEQ(resp1.StatusCode, http.StatusOK)

    // 尝试创建相同用户名的用户
    req2 := &v1.CreateUserReq{
        Username: "duplicate_user",
        Email:    "user2@example.com",
        Password: "password123",
    }

    resp2, err := tester.Request("POST", "/api/v1/user", req2, nil)
    gtest.AssertNil(err)
    defer resp2.Body.Close()

    gtest.AssertEQ(resp2.StatusCode, http.StatusBadRequest)

    // 验证返回错误码
    var errorRes v1.ErrorRes
    err = json.NewDecoder(resp2.Body).Decode(&errorRes)
    gtest.AssertNil(err)
    gtest.AssertEQ(gerror.Code(errorRes), errcode.UserDuplicate)
}
```

### 获取用户信息测试
```go
func Test_GetUser_Success(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 先创建用户
    createReq := &v1.CreateUserReq{
        Username: "get_user_test",
        Email:    "getuser@example.com",
        Password: "password123",
        Nickname: "Get User Test",
    }

    createResp, err := tester.Request("POST", "/api/v1/user", createReq, nil)
    gtest.AssertNil(err)
    defer createResp.Body.Close()

    var createRes v1.CreateUserRes
    err = json.NewDecoder(createResp.Body).Decode(&createRes)
    gtest.AssertNil(err)

    // 获取用户信息
    getResp, err := tester.AuthRequest("GET", "/api/v1/user/"+gconv.String(createRes.UserId), nil)
    gtest.AssertNil(err)
    defer getResp.Body.Close()

    gtest.AssertEQ(getResp.StatusCode, http.StatusOK)

    var getRes v1.GetUserRes
    err = json.NewDecoder(getResp.Body).Decode(&getRes)
    gtest.AssertNil(err)
    gtest.AssertEQ(getRes.UserId, createRes.UserId)
    gtest.AssertEQ(getRes.Username, "get_user_test")
    gtest.AssertEQ(getRes.Nickname, "Get User Test")
}

func Test_GetUser_NotFound(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 获取不存在的用户
    resp, err := tester.AuthRequest("GET", "/api/v1/user/999999", nil)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusNotFound)

    var errorRes v1.ErrorRes
    err = json.NewDecoder(resp.Body).Decode(&errorRes)
    gtest.AssertNil(err)
    gtest.AssertEQ(gerror.Code(errorRes), errcode.UserNotFound)
}
```

### 更新用户测试
```go
func Test_UpdateUser_Success(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 创建用户
    createReq := &v1.CreateUserReq{
        Username: "update_user_test",
        Email:    "update@example.com",
        Password: "password123",
    }

    createResp, err := tester.Request("POST", "/api/v1/user", createReq, nil)
    gtest.AssertNil(err)
    defer createResp.Body.Close()

    var createRes v1.CreateUserRes
    err = json.NewDecoder(createResp.Body).Decode(&createRes)
    gtest.AssertNil(err)

    // 更新用户信息
    updateReq := &v1.UpdateUserReq{
        Nickname: "Updated Nickname",
        Avatar:   "https://example.com/avatar.jpg",
    }

    updateResp, err := tester.AuthRequest(
        "PUT",
        "/api/v1/user/"+gconv.String(createRes.UserId),
        updateReq,
        nil,
    )
    gtest.AssertNil(err)
    defer updateResp.Body.Close()

    gtest.AssertEQ(updateResp.StatusCode, http.StatusOK)

    // 验证更新结果
    getResp, err := tester.AuthRequest("GET", "/api/v1/user/"+gconv.String(createRes.UserId), nil)
    gtest.AssertNil(err)
    defer getResp.Body.Close()

    var getRes v1.GetUserRes
    err = json.NewDecoder(getResp.Body).Decode(&getRes)
    gtest.AssertNil(err)
    gtest.AssertEQ(getRes.Nickname, "Updated Nickname")
    gtest.AssertEQ(getRes.Avatar, "https://example.com/avatar.jpg")
}
```

## 3. 认证相关API测试

### 登录测试
```go
// test/integration/auth_api_test.go
package integration

import (
    "encoding/json"
    "net/http"
    "testing"
    "time"

    "github.com/gogf/gf/v2/test/gtest"

    "项目名/api/v1"
    "项目名/test/testhelper"
)

func Test_Login_Success(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 先创建用户
    createReq := &v1.CreateUserReq{
        Username: "login_test",
        Email:    "login@example.com",
        Password: "password123",
    }

    createResp, err := tester.Request("POST", "/api/v1/user", createReq, nil)
    gtest.AssertNil(err)
    defer createResp.Body.Close()

    // 登录测试
    loginReq := &v1.LoginReq{
        Username: "login_test",
        Password: "password123",
    }

    resp, err := tester.Request("POST", "/api/v1/login", loginReq, nil)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusOK)

    var loginRes v1.LoginRes
    err = json.NewDecoder(resp.Body).Decode(&loginRes)
    gtest.AssertNil(err)
    gtest.AssertNE(loginRes.Token, "")
    gtest.AssertNE(loginRes.User, nil)
    gtest.AssertEQ(loginRes.User.Username, "login_test")

    // 验证token有效性
    authResp, err := tester.AuthRequest("GET", "/api/v1/user/me", nil)
    gtest.AssertNil(err)
    defer authResp.Body.Close()

    gtest.AssertEQ(authResp.StatusCode, http.StatusOK)
}

func Test_Login_InvalidCredentials(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 登录失败测试
    loginReq := &v1.LoginReq{
        Username: "nonexistent",
        Password: "wrongpassword",
    }

    resp, err := tester.Request("POST", "/api/v1/login", loginReq, nil)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusUnauthorized)

    var errorRes v1.ErrorRes
    err = json.NewDecoder(resp.Body).Decode(&errorRes)
    gtest.AssertNil(err)
    gtest.AssertNE(errorRes.Code, 0)
    gtest.AssertNE(errorRes.Msg, nil)
}

func Test_Token_Refresh(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 登录获取token
    err := tester.Login("refresh_test", "password123")
    gtest.AssertNil(err)

    originalToken := tester.token

    // 使用refresh token获取新token
    refreshResp, err := tester.Request("POST", "/api/v1/token/refresh", nil, map[string]string{
        "X-Refresh-Token": originalToken,
    })
    gtest.AssertNil(err)
    defer refreshResp.Body.Close()

    gtest.AssertEQ(refreshResp.StatusCode, http.StatusOK)

    var refreshRes v1.RefreshTokenRes
    err = json.NewDecoder(refreshResp.Body).Decode(&refreshRes)
    gtest.AssertNil(err)
    gtest.AssertNE(refreshRes.Token, "")
    gtest.AssertNE(refreshRes.RefreshToken, "")

    // 测试新token有效
    tester.token = refreshRes.Token
    authResp, err := tester.AuthRequest("GET", "/api/v1/user/me", nil)
    gtest.AssertNil(err)
    defer authResp.Body.Close()

    gtest.AssertEQ(authResp.StatusCode, http.StatusOK)
}
```

### 权限验证测试
```go
// test/integration/permission_test.go
package integration

import (
    "encoding/json"
    "net/http"
    "testing"

    "github.com/gogf/gf/v2/test/gtest"

    "项目名/api/v1"
    "项目名/test/testhelper"
)

func Test_Admin_Access_WithPermission(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 使用管理员账号登录
    err := tester.Login("admin", "admin123")
    gtest.AssertNil(err)

    // 访问管理员接口
    resp, err := tester.AuthRequest("GET", "/api/v1/admin/users", nil)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusOK)

    var listRes v1.ListUserRes
    err = json.NewDecoder(resp.Body).Decode(&listRes)
    gtest.AssertNil(err)
    gtest.AssertGT(len(listRes.Users), 0)
}

func Test_Admin_Access_WithoutPermission(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 使用普通用户登录
    err := tester.Login("normal_user", "password123")
    gtest.AssertNil(err)

    // 尝试访问管理员接口
    resp, err := tester.AuthRequest("GET", "/api/v1/admin/users", nil)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusForbidden)

    var errorRes v1.ErrorRes
    err = json.NewDecoder(resp.Body).Decode(&errorRes)
    gtest.AssertNil(err)
    gtest.AssertEQ(gerror.Code(errorRes), errcode.PermissionDenied)
}
```

## 4. 业务API测试

### 订单API测试
```go
// test/integration/order_api_test.go
package integration

import (
    "encoding/json"
    "net/http"
    "testing"
    "time"

    "github.com/gogf/gf/v2/test/gtest"

    "项目名/api/v1"
    "项目名/test/testhelper"
)

func Test_CreateOrder_Flow(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 1. 创建用户并登录
    err := tester.Login("order_user", "password123")
    gtest.AssertNil(err)

    // 2. 检查库存
    checkStockReq := &v1.CheckStockReq{
        ProductId: 1,
        Quantity: 2,
    }

    stockResp, err := tester.AuthRequest("GET", "/api/v1/product/1/stock?quantity=2", nil)
    gtest.AssertNil(err)
    defer stockResp.Body.Close()

    gtest.AssertEQ(stockResp.StatusCode, http.StatusOK)

    var stockRes v1.CheckStockRes
    err = json.NewDecoder(stockResp.Body).Decode(&stockRes)
    gtest.AssertNil(err)
    gtest.AssertTrue(stockRes.Available)

    // 3. 创建订单
    createOrderReq := &v1.CreateOrderReq{
        ProductId: 1,
        Quantity: 2,
    }

    orderResp, err := tester.AuthRequest("POST", "/api/v1/order", createOrderReq, nil)
    gtest.AssertNil(err)
    defer orderResp.Body.Close()

    gtest.AssertEQ(orderResp.StatusCode, http.StatusOK)

    var createRes v1.CreateOrderRes
    err = json.NewDecoder(orderResp.Body).Decode(&createRes)
    gtest.AssertNil(err)
    gtest.AssertGT(createRes.OrderId, uint64(0))

    // 4. 验证订单创建
    getOrderResp, err := tester.AuthRequest("GET", "/api/v1/order/"+gconv.String(createRes.OrderId), nil)
    gtest.AssertNil(err)
    defer getOrderResp.Body.Close()

    gtest.AssertEQ(getOrderResp.StatusCode, http.StatusOK)

    var getRes v1.GetOrderRes
    err = json.NewDecoder(getOrderResp.Body).Decode(&getRes)
    gtest.AssertNil(err)
    gtest.AssertEQ(getRes.OrderId, createRes.OrderId)
    gtest.AssertEQ(getRes.Status, consts.OrderStatusPending)
}

func Test_Payment_Flow(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 1. 创建订单
    err := tester.Login("payment_user", "password123")
    gtest.AssertNil(err)

    createOrderReq := &v1.CreateOrderReq{
        ProductId: 1,
        Quantity: 1,
        PaymentType: "wechat",
    }

    orderResp, err := tester.AuthRequest("POST", "/api/v1/order", createOrderReq, nil)
    gtest.AssertNil(err)
    defer orderResp.Body.Close()

    var createRes v1.CreateOrderRes
    err = json.NewDecoder(orderResp.Body).Decode(&createRes)
    gtest.AssertNil(err)

    // 2. 创建支付
    createPaymentReq := &v1.CreatePaymentReq{
        OrderId:     createRes.OrderId,
        Amount:      99.00,
        PaymentType: "wechat",
    }

    paymentResp, err := tester.AuthRequest("POST", "/api/v1/payment", createPaymentReq, nil)
    gtest.AssertNil(err)
    defer paymentResp.Body.Close()

    gtest.AssertEQ(paymentResp.StatusCode, http.StatusOK)

    var paymentRes v1.CreatePaymentRes
    err = json.NewDecoder(paymentResp.Body).Decode(&paymentRes)
    gtest.AssertNil(err)
    gtest.AssertGT(paymentRes.PaymentId, uint64(0))

    // 3. 模拟支付回调
    callbackReq := map[string]interface{}{
        "id":         "notify_123",
        "eventType":  "TRANSACTION.SUCCESS",
        "resource": map[string]interface{}{
            "transaction_id": paymentRes.TransactionId,
            "trade_state":   "SUCCESS",
        },
    }

    callbackResp, err := tester.Request(
        "POST",
        "/api/v1/payment/wechat/callback",
        callbackReq,
        map[string]string{
            "Wechatpay-Signature": "test_signature",
        },
    )
    gtest.AssertNil(err)
    defer callbackResp.Body.Close()

    gtest.AssertEQ(callbackResp.StatusCode, http.StatusOK)

    // 4. 验证订单状态更新
    getOrderResp, err := tester.AuthRequest("GET", "/api/v1/order/"+gconv.String(createRes.OrderId), nil)
    gtest.AssertNil(err)
    defer getOrderResp.Body.Close()

    var getRes v1.GetOrderRes
    err = json.NewDecoder(getOrderResp.Body).Decode(&getRes)
    gtest.AssertNil(err)
    gtest.AssertEQ(getRes.Status, consts.OrderStatusPaid)
}
```

## 5. 文件上传API测试

```go
// test/integration/file_api_test.go
package integration

import (
    "bytes"
    "mime/multipart"
    "net/http"
    "testing"
    "time"

    "github.com/gogf/gf/v2/test/gtest"

    "项目名/test/testhelper"
)

func Test_File_Upload_Image(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 准备测试文件
    testData := []byte("test image content")

    // 创建multipart form
    body := &bytes.Buffer{}
    writer := multipart.NewWriter(body)

    part, _ := writer.CreateFormFile("file", "test.jpg", bytes.NewReader(testData))
    part.Header.Set("Content-Type", "image/jpeg")
    part.Header.Set("Content-Disposition", `form-data; filename="test.jpg"`)

    _, err := writer.Write(testData)
    gtest.AssertNil(err)
    writer.Close()

    // 发送上传请求
    headers := map[string]string{
        "Content-Type": writer.FormDataContentType(),
        "X-File-Type": "image",
    }

    resp, err := tester.AuthRequest(
        "POST",
        "/api/v1/file/upload",
        body,
        headers,
    )
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusOK)

    // 验证返回结果
    var uploadRes struct {
        FileUrl string `json:"fileUrl"`
        FileId string `json:"fileId"`
    }
    err = json.NewDecoder(resp.Body).Decode(&uploadRes)
    gtest.AssertNil(err)
    gtest.AssertNE(uploadRes.FileUrl, "")
    gtest.AssertNE(uploadRes.FileId, "")
}

func Test_File_Upload_LargeFile(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 创建大文件（1MB）
    largeData := make([]byte, 1024*1024)
    for i := range largeData {
        largeData[i] = byte(i % 256)
    }

    body := &bytes.Buffer{}
    writer := multipart.NewWriter(body)

    part, _ := writer.CreateFormFile("file", "large.txt", bytes.NewReader(largeData))
    part.Header.Set("Content-Type", "text/plain")

    _, err := writer.Write(largeData)
    gtest.AssertNil(err)
    writer.Close()

    headers := map[string]string{
        "Content-Type": writer.FormDataContentType(),
        "X-File-Type": "document",
    }

    resp, err := tester.AuthRequest("POST", "/api/v1/file/upload", body, headers)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusOK)
}
```

## 6. 国际化API测试

```go
// test/integration/i18n_api_test.go
package integration

import (
    "net/http"
    "testing"

    "github.com/gogf/gf/v2/test/gtest"

    "项目名/test/testhelper"
)

func Test_API_With_Chinese_Language(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 设置中文语言
    headers := map[string]string{
        "Accept-Language": "zh-CN,zh;q=0.9",
    }

    // 测试参数验证错误
    req := &v1.CreateUserReq{
        Username: "",  // 空用户名
        Email:    "test@example.com",
        Password: "password123",
    }

    resp, err := tester.Request("POST", "/api/v1/user", req, headers)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusBadRequest)

    // 验证中文错误消息
    var errorRes v1.ErrorRes
    err = json.NewDecoder(resp.Body).Decode(&errorRes)
    gtest.AssertNil(err)

    // 错误消息应该是中文
    gtest.AssertContains(*errorRes.Msg, "用户名")
}

func Test_API_With_English_Language(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 设置英文语言
    headers := map[string]string{
        "Accept-Language": "en-US,en;q=0.9",
    }

    req := &v1.CreateUserReq{
        Username: "",  // 空用户名
        Email:    "test@example.com",
        Password: "password123",
    }

    resp, err := tester.Request("POST", "/api/v1/user", req, headers)
    gtest.AssertNil(err)
    defer resp.Body.Close()

    gtest.AssertEQ(resp.StatusCode, http.StatusBadRequest)

    // 验证英文错误消息
    var errorRes v1.ErrorRes
    err = json.NewDecoder(resp.Body).Decode(&errorRes)
    gtest.AssertNil(err)

    // 错误消息应该是英文
    gtest.AssertContains(*errorRes.Msg, "Username")
}
```

## 7. 并发测试

```go
// test/integration/concurrent_test.go
package integration

import (
    "sync"
    "testing"
    "time"

    "github.com/gogf/gf/v2/test/gtest"

    "项目名/api/v1"
    "项目名/test/testhelper"
)

func Test_Concurrent_User_Creation(t *testing.T) {
    tester := testhelper.NewAPITester()

    const numGoroutines = 10
    var wg sync.WaitGroup
    wg.Add(numGoroutines)

    errors := make(chan error, numGoroutines)

    // 并发创建用户
    for i := 0; i < numGoroutines; i++ {
        go func(id int) {
            defer wg.Done()

            req := &v1.CreateUserReq{
                Username: fmt.Sprintf("concurrent_user_%d", id),
                Email:    fmt.Sprintf("user%d@example.com", id),
                Password: "password123",
                Nickname: fmt.Sprintf("User %d", id),
            }

            _, err := tester.Request("POST", "/api/v1/user", req, nil)
            errors <- err
        }(i)
    }

    // 等待所有goroutine完成
    wg.Wait()
    close(errors)

    // 检查是否有错误
    for err := range errors {
        gtest.AssertNil(err)
    }
}

func Test_Concurrent_API_Calls(t *testing.T) {
    tester := testhelper.NewAPITester()

    // 先登录获取token
    err := tester.Login("concurrent_user", "password123")
    gtest.AssertNil(err)

    const numCalls = 20
    var wg sync.WaitGroup
    wg.Add(numCalls)

    // 并发API调用
    for i := 0; i < numCalls; i++ {
        go func(id int) {
            defer wg.Done()

            // 随机选择API调用
            apis := []string{
                "/api/v1/user/me",
                "/api/v1/user/stats",
                "/api/v1/user/activity",
            }
            api := apis[id%len(apis)]

            _, err := tester.AuthRequest("GET", api, nil)
            if err != nil {
                g.Logf("API调用失败: %v", err)
            }
        }(i)
    }

    wg.Wait()

    // 等待一段时间让请求完成
    time.Sleep(100 * time.Millisecond)
}
```

## 8. 性能测试

```go
// test/performance/api_performance_test.go
package performance

import (
    "testing"
    "time"
)

import "github.com/gogf/gf/v2/test/gtest"

    "项目名/test/testhelper"
)

func Benchmark_API_Login(b *testing.B) {
    tester := testhelper.NewAPITester()

    // 预热
    err := tester.Login("benchmark_user", "password123")
    gtest.AssertNil(err)

    b.ResetTimer()
    b.RunParallel(func(pb *testing.PB) {
        for i := 0; i < pb.N; i++ {
            req := &v1.LoginReq{
                Username: "benchmark_user",
                Password: "password123",
            }

            _, err := tester.Request("POST", "/api/v1/login", req, nil)
            if err != nil {
                b.Fatal(err)
            }
        }
    })
}

func Benchmark_API_User_Get(b *testing.B) {
    tester := testhelper.NewAPITester()

    // 预热
    err := tester.Login("benchmark_user", "password123")
    gtest.AssertNil(err)

    userId := uint64(1)

    b.ResetTimer()
    b.RunParallel(func(pb *testing.PB) {
        for i := 0; i < pb.N; i++ {
            _, err := tester.AuthRequest("GET", "/api/v1/user/"+gconv.String(userId), nil)
            if err != nil {
                b.Fatal(err)
            }
        }
    })
}

func Benchmark_API_List_Users(b *testing.B) {
    tester := testhelper.NewAPITester()

    // 预热
    err := tester.Login("list_user", "password123")
    gtest.AssertNil(err)

    b.ResetTimer()
    b.RunParallel(func(pb *testing.PB) {
        for i := 0; i < pb.N; i++ {
            _, err := tester.AuthRequest("GET", "/api/v1/users?page=1&size=20", nil)
            if err != nil {
                b.Fatal(err)
            }
        }
    })
}
```

## 9. 测试自动化

### CI/CD集成
```bash
# .github/workflows/go-tests.yml
name: Go Tests

on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    services:
      - mysql:8.0
      - redis:7
    env:
      DB_PASSWORD: ${{ secrets.DB_PASSWORD }}
      REDIS_PASSWORD: ${{ secrets.REDIS_PASSWORD }}

    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.21"

      - name: Cache Go modules
        uses: actions/cache@v3
        with:
          path: |
            ~/go/pkg/mod
            ~/.cache/go/build
          key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}

      - name: Setup Test Database
        run: |
          mysql -u root -p$DB_PASSWORD -e "
          CREATE DATABASE IF NOT EXISTS test;
          USE test;
          SOURCE manifest/sql/init.sql;
          "

      - name: Run Tests
        run: |
          go test ./test/... -v -race

      - name: Upload Test Results
        uses: actions/upload-artifact@v3
        if: always
        with:
          name: test-results
          path: test-results/
        continue-on-error: true
```

## 10. 测试最佳实践

1. **测试数据管理**：
   - 使用事务回滚保持数据清洁
   - 测试数据使用有意义的名称
   - 及时清理测试文件

2. **测试断言**：
   - 使用具体的期望值而不是范围
   - 验证业务逻辑结果
   - 包含错误场景测试

3. **并发测试**：
   - 使用WaitGroup等待goroutines
   - 注意竞态条件
   - 验证并发安全性

4. **性能测试**：
   - 使用Benchmark进行性能测试
   - 预热避免首次调用影响
   - 使用Parallel进行并发测试

5. **测试组织**：
   - 按功能模块组织测试文件
   - 使用清晰的测试命名
   - 保持测试的可维护性

违反这些规则的代码将不会被接受！