package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/golang-jwt/jwt/v5"

	v1 "goframe-template-single/api/auth/v1"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/model/entity"
)

// Token JWT Token验证中间件
func (s *sMiddleware) Token(r *ghttp.Request) {
	// 获取Authorization头部
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "Missing Authorization header",
		})
		return
	}

	// 检查Bearer类型
	if !strings.HasPrefix(authHeader, "Bearer ") {
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "Invalid Authorization header format",
		})
		return
	}

	// 提取token
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	// 解析和验证token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}

		// 从token中获取客户端Id（sub）
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return nil, jwt.ErrInvalidKey
		}

		clientId, ok := claims["sub"].(string)
		if !ok || clientId == "" {
			return nil, jwt.ErrInvalidKey
		}

		// 从数据库获取客户端信息（带缓存）
		var client *entity.Oauth2Client
		err := dao.Oauth2Client.Ctx(r.Context()).Cache(gdb.CacheOption{
			Duration: time.Hour,
			Name:     "oauth2_client:" + clientId,
			Force:    false,
		}).Where(dao.Oauth2Client.Columns().ClientId, clientId).Scan(&client)
		if err != nil || client == nil {
			return nil, jwt.ErrInvalidKey
		}

		// 返回客户端密钥用于验证签名
		return []byte(client.ClientSecret), nil
	})

	// 检查解析错误
	if err != nil {
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "Invalid token: " + err.Error(),
		})
		return
	}

	// 验证token有效性
	if !token.Valid {
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "Invalid token",
		})
		return
	}

	// 检查token是否过期
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  "Invalid token claims",
		})
		return
	}

	// 检查过期时间
	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			r.Response.Status = http.StatusUnauthorized
			r.Response.WriteJson(g.Map{
				"code": 401,
				"msg":  "Token expired",
			})
			return
		}
	}

	// 将token信息放入上下文
	if ok {
		// 创建TokenClaim结构体
		tokenClaim := &v1.TokenClaim{
			JTI: claims["jti"].(string),
			ISS: claims["iss"].(string),
			SUB: claims["sub"].(string),
			AUD: claims["aud"].(string),
			IAT: int64(claims["iat"].(float64)),
			EXP: int64(claims["exp"].(float64)),
		}

		// 将token claim放入上下文
		ctx := context.WithValue(r.Context(), "tokenClaim", tokenClaim)

		// 将user信息放入上下文（如果存在）
		if user, exists := claims["user"]; exists {
			ctx = context.WithValue(ctx, "user", uint64(user.(float64)))
		}

		// 将client信息放入上下文
		ctx = context.WithValue(ctx, "clientId", claims["sub"].(string))

		r.SetCtx(ctx)

		// 记录日志
		g.Log().Debugf(r.Context(), "Token 验证通过 %s, userId %v",
			claims["sub"].(string), claims["user"])
	}

	// 验证通过，继续处理请求
	r.Middleware.Next()
}

// GetUserId 获取用户信息
func (s *sMiddleware) GetUserId(ctx context.Context) uint64 {
	return ctx.Value("user").(uint64)
}

// GetClientId 获取客户端信息
func (s *sMiddleware) GetClientId(ctx context.Context) string {
	return ctx.Value("clientId").(string)
}
