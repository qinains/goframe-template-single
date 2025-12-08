---
name: route-tester
description: GoFrame项目路由测试指南。使用此技能测试API接口、验证路由功能、调试认证问题。包含基于OAuth2 JWT的认证测试方法。
triggers:
  keywords:
    - "测试接口"
    - "测试路由"
    - "API测试"
    - "接口调试"
    - "认证测试"
    - "JWT测试"
  file_patterns:
    - "internal/controller/*"
    - "api/*"
  intent_patterns:
    - "测试.*接口"
    - "验证.*路由"
    - "调试.*API"
enforcement_level: suggest
---

# GoFrame 路由测试指南

## 项目认证系统

本GoFrame项目使用：
- **OAuth2 + JWT** 认证机制
- **Bearer Token** 认证头传递
- **Casbin** 权限控制
- **动态客户端密钥** 验证

## 测试准备

### 1. 获取测试Token

```bash
# 登录获取JWT Token
LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "123456"
  }')

# 提取token
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.data.token')
echo "Token: $TOKEN"
```

### 2. 创建测试客户端（如果需要）

```bash
# 创建OAuth2客户端
curl -X POST http://localhost:8080/api/v1/oauth/client \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{
    "name": "Test Client",
    "clientId": "test_client_id",
    "clientSecret": "test_client_secret",
    "redirectUri": "http://localhost:3000/callback",
    "scopes": ["read", "write"]
  }'
```

## API测试方法

### 1. 基础GET请求测试

```bash
# 带认证的GET请求
test_get() {
    local path=$1
    echo "Testing GET: $path"
    curl -s -H "Authorization: Bearer $TOKEN" \
         http://localhost:8080$path | jq
}

# 使用示例
test_get "/api/v1/user/profile"
test_get "/api/v1/users?page=1&size=10"
```

### 2. POST请求测试

```bash
# 创建商品测试
curl -X POST http://localhost:8080/api/v1/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "测试商品",
    "price": 1999,
    "categoryId": 1,
    "description": "这是一个测试商品"
  }' | jq

# 创建订单测试
curl -X POST http://localhost:8080/api/v1/order \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "items": [
      {
        "productId": 1,
        "quantity": 2,
        "price": 1999
      }
    ],
    "shippingAddress": {
      "name": "张三",
      "phone": "13800138000",
      "address": "北京市朝阳区xxx街道"
    }
  }' | jq
```

### 3. PUT/PATCH请求测试

```bash
# 更新商品
curl -X PUT http://localhost:8080/api/v1/product/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "更新后的商品名称",
    "price": 2999,
    "status": 1
  }' | jq

# 更新订单状态（管理员操作）
curl -X PATCH http://localhost:8080/api/v1/order/123/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "status": 2,
    "remark": "订单已发货"
  }' | jq
```

### 4. DELETE请求测试

```bash
# 删除商品（软删除）
curl -X DELETE http://localhost:8080/api/v1/product/1 \
  -H "Authorization: Bearer $TOKEN" \
  -v

# 批量删除
curl -X DELETE http://localhost:8080/api/v1/products/batch \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "ids": [1, 2, 3]
  }' | jq
```

## 测试脚本模板

### 1. 完整测试脚本

```bash
#!/bin/bash
# test-apis.sh

set -e

BASE_URL="http://localhost:8080"
USERNAME="admin"
PASSWORD="123456"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 获取Token
get_token() {
    log_info "获取认证Token..."

    RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
        -H "Content-Type: application/json" \
        -d "{
            \"username\": \"$USERNAME\",
            \"password\": \"$PASSWORD\"
        }")

    TOKEN=$(echo $RESPONSE | jq -r '.data.token')

    if [ -z "$TOKEN" ] || [ "$TOKEN" = "null" ]; then
        log_error "获取Token失败"
        echo "响应: $RESPONSE"
        exit 1
    fi

    log_info "Token获取成功"
    export TOKEN
}

# 测试函数
test_api() {
    local method=$1
    local path=$2
    local data=$3
    local description=$4

    echo -e "\n${YELLOW}=== $description ===${NC}"
    echo "请求: $method $path"

    if [ "$method" = "GET" ]; then
        RESPONSE=$(curl -s -H "Authorization: Bearer $TOKEN" "$BASE_URL$path")
    elif [ "$method" = "DELETE" ]; then
        RESPONSE=$(curl -s -X DELETE -H "Authorization: Bearer $TOKEN" "$BASE_URL$path")
    else
        RESPONSE=$(curl -s -X "$method" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $TOKEN" \
            -d "$data" \
            "$BASE_URL$path")
    fi

    # 显示响应
    echo $RESPONSE | jq

    # 检查状态
    CODE=$(echo $RESPONSE | jq -r '.code')
    if [ "$CODE" = "0" ]; then
        log_info "请求成功"
    else
        log_error "请求失败: $CODE"
        MESSAGE=$(echo $RESPONSE | jq -r '.msg // "无错误消息"')
        echo "错误信息: $MESSAGE"
    fi
}

# 主测试流程
main() {
    log_info "开始API测试"

    # 获取Token
    get_token

    # 测试用户相关接口
    test_api "GET" "/api/v1/user/profile" "" "获取用户信息"
    test_api "GET" "/api/v1/users?page=1&size=5" "" "获取用户列表"

    # 测试商品相关接口
    test_api "GET" "/api/v1/products?page=1&size=5" "" "获取商品列表"

    # 创建测试商品
    PRODUCT_DATA='{
        "name": "API测试商品",
        "price": 999,
        "categoryId": 1,
        "description": "通过API创建的测试商品"
    }'
    test_api "POST" "/api/v1/product" "$PRODUCT_DATA" "创建商品"

    # 提取商品ID用于后续测试
    PRODUCT_ID=$(echo $RESPONSE | jq -r '.data.id')
    if [ -n "$PRODUCT_ID" ] && [ "$PRODUCT_ID" != "null" ]; then
        # 更新商品
        UPDATE_DATA='{"name":"更新后的商品名称","price":1999}'
        test_api "PUT" "/api/v1/product/$PRODUCT_ID" "$UPDATE_DATA" "更新商品"

        # 删除商品
        test_api "DELETE" "/api/v1/product/$PRODUCT_ID" "" "删除商品"
    fi

    # 测试订单接口
    ORDER_DATA='{
        "items": [
            {
                "productId": 1,
                "quantity": 1,
                "price": 1999
            }
        ]
    }'
    test_api "POST" "/api/v1/order" "$ORDER_DATA" "创建订单"

    log_info "API测试完成"
}

# 执行测试
main "$@"
```

### 2. 权限测试脚本

```bash
#!/bin/bash
# test-permissions.sh

# 测试未认证访问
echo "=== 测试未认证访问 ==="
curl -s http://localhost:8080/api/v1/user/profile | jq
# 应返回401错误

# 测试普通用户访问管理员接口
echo -e "\n=== 测试权限不足 ==="
curl -s -H "Authorization: Bearer $USER_TOKEN" \
     http://localhost:8080/api/v1/admin/users | jq
# 应返回403错误

# 测试管理员访问
echo -e "\n=== 测试管理员权限 ==="
curl -s -H "Authorization: Bearer $ADMIN_TOKEN" \
     http://localhost:8080/api/v1/admin/users | jq
# 应返回用户列表
```

## Go测试框架集成

### 1. 测试辅助工具

```go
// test/helper/auth.go
package helper

import (
    "context"
    "testing"
    "time"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
    "github.com/stretchr/testify/assert"
)

// AuthClient 认证测试客户端
type AuthClient struct {
    token   string
    headers map[string]string
    client  *ghttp.Client
}

// NewAuthClient 创建认证客户端
func NewAuthClient(t *testing.T) *AuthClient {
    c := g.Client()

    // 登录获取token
    response, err := c.Post(context.Background(), "/api/v1/auth/login", g.Map{
        "username": "admin",
        "password": "123456",
    })

    assert.NoError(t, err)
    assert.Equal(t, 200, response.StatusCode)

    // 解析响应
    res := struct {
        Code int         `json:"code"`
        Data g.Map      `json:"data"`
        Msg  string      `json:"msg"`
    }{}

    err = response.UnmarshalJson(&res)
    assert.NoError(t, err)
    assert.Equal(t, 0, res.Code)

    token := res.Data["token"].String()
    assert.NotEmpty(t, token)

    return &AuthClient{
        token: token,
        headers: map[string]string{
            "Authorization": "Bearer " + token,
            "Content-Type": "application/json",
        },
        client: c,
    }
}

// Request 通用请求方法
func (ac *AuthClient) Request(t *testing.T, method, path string, data interface{}) *ghttp.ClientResponse {
    var response *ghttp.ClientResponse
    var err error

    ctx := context.Background()

    switch method {
    case "GET":
        response, err = ac.client.Get(ctx, path, ac.headers)
    case "POST":
        response, err = ac.client.Post(ctx, path, data, ac.headers)
    case "PUT":
        response, err = ac.client.Put(ctx, path, data, ac.headers)
    case "DELETE":
        response, err = ac.client.Delete(ctx, path, ac.headers)
    default:
        t.Fatalf("不支持的HTTP方法: %s", method)
    }

    assert.NoError(t, err)
    return response
}
```

### 2. 控制器测试示例

```go
// test/controller/product_test.go
package controller

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "goframe-template-single/test/helper"
)

func TestProductController(t *testing.T) {
    // 创建认证客户端
    auth := helper.NewAuthClient(t)

    t.Run("CreateProduct", func(t *testing.T) {
        data := g.Map{
            "name":       "测试商品",
            "price":      1999,
            "categoryId": 1,
        }

        response := auth.Request(t, "POST", "/api/v1/product", data)

        // 验证响应
        assert.Equal(t, 200, response.StatusCode)

        var res struct {
            Code int    `json:"code"`
            Data g.Map `json:"data"`
            Msg  string `json:"msg"`
        }

        err := response.UnmarshalJson(&res)
        assert.NoError(t, err)
        assert.Equal(t, 0, res.Code)
        assert.NotEmpty(t, res.Data["id"])
    })

    t.Run("GetProductList", func(t *testing.T) {
        response := auth.Request(t, "GET", "/api/v1/products?page=1&size=10", nil)

        assert.Equal(t, 200, response.StatusCode)

        var res struct {
            Code int `json:"code"`
            Data struct {
                List []g.Map `json:"list"`
                Page int     `json:"page"`
                Size int     `json:"size"`
                Total int    `json:"total"`
            } `json:"data"`
        }

        err := response.UnmarshalJson(&res)
        assert.NoError(t, err)
        assert.Equal(t, 0, res.Code)
        assert.GreaterOrEqual(t, len(res.Data.List), 0)
    })
}
```

## 性能测试

### 1. 使用Apache Bench (ab)

```bash
# 安装: apt install apache2-utils

# 测试GET接口
ab -n 1000 -c 10 \
   -H "Authorization: Bearer $TOKEN" \
   http://localhost:8080/api/v1/products

# 测试POST接口
ab -n 100 -c 5 \
   -p post_data.json \
   -T application/json \
   -H "Authorization: Bearer $TOKEN" \
   http://localhost:8080/api/v1/product
```

### 2. 使用wrk

```bash
# 安装: brew install wrk

# Lua脚本: post.lua
wrk.method = "POST"
wrk.body = '{"name":"压力测试商品","price":999,"categoryId":1}'
wrk.headers["Content-Type"] = "application/json"
wrk.headers["Authorization"] = "Bearer " .. os.getenv("TOKEN")

# 执行压力测试
export TOKEN="your_token_here"
wrk -t12 -c400 -d30s \
    --script=post.lua \
    http://localhost:8080/api/v1/product
```

## 常见问题

### 1. Token过期处理

```bash
# 检查Token是否过期
check_token() {
    DECODED=$(echo $TOKEN | cut -d. -f2 | base64 -d 2>/dev/null || echo "{}")
    EXP=$(echo $DECODED | jq -r '.exp // 0')
    NOW=$(date +%s)

    if [ $NOW -gt $EXP ]; then
        echo "Token已过期，重新获取..."
        get_token
    fi
}
```

### 2. 错误响应处理

```bash
# 统一错误处理
handle_response() {
    local response=$1

    CODE=$(echo $response | jq -r '.code')

    case $CODE in
        0)
            echo "✅ 请求成功"
            ;;
        401)
            echo "❌ 未授权，检查Token"
            ;;
        403)
            echo "❌ 权限不足"
            ;;
        422)
            echo "❌ 参数错误: $(echo $response | jq -r '.msg')"
            ;;
        500)
            echo "❌ 服务器错误"
            ;;
        *)
            echo "❓ 未知错误: $CODE"
            ;;
    esac
}
```

### 3. 批量测试脚本

```bash
#!/bin/bash
# batch-test.sh

# 测试文件列表
TESTS=(
    "test-auth.sh"
    "test-product.sh"
    "test-order.sh"
    "test-user.sh"
)

# 执行所有测试
for test in "${TESTS[@]}"; do
    if [ -f "$test" ]; then
        echo "执行: $test"
        bash "$test"
        echo "------------------------"
    fi
done
```

## 最佳实践

1. **环境隔离**
   - 使用独立的测试数据库
   - 测试前后清理数据
   - 使用Docker容器化测试环境

2. **数据管理**
   - 使用fixture准备测试数据
   - 每个测试用例独立
   - 使用事务回滚

3. **CI/CD集成**
   - 在GitHub Actions中运行测试
   - 并行执行测试用例
   - 生成测试报告

4. **监控和日志**
   - 记录请求和响应
   - 监控接口性能
   - 错误告警机制