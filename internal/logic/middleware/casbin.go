package middleware

import (
	"context"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/service"
	"goframe-template-single/internal/utility/response"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Casbin 权限中间件实现
func (s *sMiddleware) Casbin(r *ghttp.Request) {
	ctx := r.Context()

	// 获取当前用户ID
	userId := service.Middleware().GetUserId(ctx)

	// 获取请求路径和方法
	path := r.URL.Path
	method := r.Method

	// 将用户ID转换为字符串作为主体
	subject := service.Auth().GetUserSubject(ctx, userId)

	// 检查权限
	if !checkPermission(ctx, subject, path, method) {
		response.Forbidden(r, "Permission denied")
		return
	}

	// 继续执行下一个中间件
	r.Middleware.Next()
}

// checkPermission 检查权限
func checkPermission(ctx context.Context, subject, object, action string) bool {
	// 获取Casbin服务
	casbinService := service.Casbin()
	if casbinService == nil {
		g.Log().Error(ctx, "Casbin service not available")
		return false
	}

	// 检查权限
	result, err := casbinService.CheckPermission(ctx, &model.CheckPermissionInput{
		Subject: subject,
		Object:  object,
		Action:  action,
	})

	if err != nil {
		g.Log().Errorf(ctx, "Failed to check permission: %v", err)
		return false
	}

	g.Log().Debugf(ctx, "Permission check result: subject=%s, object=%s, action=%s, allowed=%v",
		subject, object, action, result.Allowed)

	return result.Allowed
}

// CasbinWithSubject 带指定主体的权限中间件
func CasbinWithSubject(subject string) func(r *ghttp.Request) {
	return func(r *ghttp.Request) {
		ctx := r.Context()

		// 获取请求路径和方法
		path := r.URL.Path
		method := r.Method

		// 检查权限
		if !checkPermission(ctx, subject, path, method) {
			response.Forbidden(r, "Permission denied")
			return
		}

		// 继续执行下一个中间件
		r.Middleware.Next()
	}
}

// CasbinWithRoles 带角色的权限中间件
func CasbinWithRoles(roles ...string) func(r *ghttp.Request) {
	return func(r *ghttp.Request) {
		ctx := r.Context()

		// 获取当前用户ID
		userId := service.Middleware().GetUserId(ctx)
		if userId == 0 {
			response.Unauthorized(r, "Unauthorized")
			return
		}

		// 获取用户的角色
		userRoles := service.Auth().GetUserRoles(ctx, userId)
		hasRole := false
		for _, role := range roles {
			if slices.Contains(userRoles, role) {
				hasRole = true
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			response.Forbidden(r, "Forbidden: insufficient role")
			return
		}

		// 继续执行权限检查
		service.Middleware().Casbin(r)
	}
}

// CasbinOption Casbin中间件选项
type CasbinOption struct {
	SkipPaths    []string // 跳过权限检查的路径
	SkipMethods  []string // 跳过权限检查的方法
	RequiredRole string   // 必须的角色
}

// CasbinWithOptions 带选项的权限中间件
func CasbinWithOptions(option CasbinOption) func(r *ghttp.Request) {
	return func(r *ghttp.Request) {
		ctx := r.Context()

		// 检查是否需要跳过权限检查
		path := r.URL.Path
		method := r.Method

		// 检查跳过路径
		for _, skipPath := range option.SkipPaths {
			if strings.HasPrefix(path, skipPath) {
				r.Middleware.Next()
				return
			}
		}

		// 检查跳过方法
		if slices.Contains(option.SkipMethods, method) {
			r.Middleware.Next()
			return
		}

		// 检查必需角色
		if option.RequiredRole != "" {
			userId := service.Middleware().GetUserId(ctx)
			if userId == 0 {
				response.Unauthorized(r, "Unauthorized")
				return
			}

			userRoles := service.Auth().GetUserRoles(ctx, userId)
			hasRole := slices.Contains(userRoles, option.RequiredRole)

			if !hasRole {
				response.Forbidden(r, "Forbidden: insufficient role")
				return
			}
		}

		// 执行权限检查
		service.Middleware().Casbin(r)
	}
}
