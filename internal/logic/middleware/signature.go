package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Signature API签名验证中间件
func (s *sMiddleware) Signature(r *ghttp.Request) {
	// 获取签名相关头部
	apiKey := r.Header.Get("X-API-Key")
	timestamp := r.Header.Get("X-Timestamp")
	nonce := r.Header.Get("X-Nonce")
	signature := r.Header.Get("X-Signature")

	// 验证必要参数
	if apiKey == "" || timestamp == "" || signature == "" || nonce == "" {
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(
			g.Map{
				"code": 401,
				"msg":  "Missing authentication headers",
			})
		return
	}

	// 验证时间戳（防重放攻击，5分钟内有效）
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "Invalid timestamp format",
		})
		return
	}

	currentTime := time.Now().UnixMilli()
	if abs64(currentTime-ts) > 300 { // 5分钟
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "Request timestamp expired",
		})
		return
	}

	// 获取apiSecret（实际项目中应从数据库或配置中获取）
	apiSecret := getApiSecret(apiKey)
	if apiSecret == "" {
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "Invalid API key",
		})
		return
	}

	// 生成签名字符串
	signString := buildSignString(r, apiKey, timestamp, nonce)

	// 计算期望的签名
	expectedSignature := generateSignature(signString, apiSecret)

	// 验证签名
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		g.Log().Errorf(r.Context(), "Signature verification failed. Expected: %s, Got: %s, SignString: %s",
			expectedSignature, signature, signString)
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "Invalid signature",
		})
		return
	}

	// 验证通过，继续处理请求
	r.Middleware.Next()
}

// buildSignString 构建签名字符串
func buildSignString(r *ghttp.Request, apiKey, timestamp, nonce string) string {
	method := r.Method
	path := r.URL.Path

	// 处理查询参数（按key排序）
	queryParams := ""
	if len(r.URL.RawQuery) > 0 {
		params := r.GetQueryMap()
		keys := make([]string, 0, len(params))
		for k := range params {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		paramPairs := make([]string, 0, len(keys))
		for _, k := range keys {
			paramPairs = append(paramPairs, fmt.Sprintf("%s=%s", k, params[k]))
		}
		queryParams = strings.Join(paramPairs, "&")
	}

	// 获取请求体
	body := ""
	if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
		bodyBytes := r.GetBody()
		body = string(bodyBytes)
	}

	// 拼接签名字符串: METHOD + PATH + QUERY + BODY + TIMESTAMP + APIKEY
	signString := fmt.Sprintf("%s%s%s%s%s%s%s",
		strings.ToUpper(method), path, queryParams, body, timestamp, apiKey, nonce)

	return signString
}

// generateSignature 使用HMAC-SHA256生成签名
func generateSignature(data, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// getApiSecret 获取API密钥（实际项目中应从数据库获取）
func getApiSecret(apiKey string) string {
	// 这里应该从数据库或配置文件中获取对应的apiSecret
	// 当前版本为示例实现，实际使用时应替换为数据库查询
	// 注意：后续版本需要实现从数据库或配置服务获取API密钥的逻辑
	if apiKey == "" {
		return ""
	}

	// 临时实现，用于验证签名逻辑
	// 生产环境中应该从安全的配置或密钥管理服务中获取
	return "demo_api_secret_key_" + apiKey
}

// abs64 计算int64的绝对值
func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
