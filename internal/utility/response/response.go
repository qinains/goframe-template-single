package response

import (
	"goframe-template-single/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// JsonResponse 数据返回通用JSON数据结构.
type JsonResponse struct {
	Code int     `json:"code" dc:"0表示成功，400表示请求错误，401表示未授权，403表示禁止访问，404表示未找到，422其他表示错误，500表示服务器错误"`
	Msg  *string `json:"msg,omitempty" dc:"错误消息"`
	Data any     `json:"data,omitempty" dc:"响应数据"`
}

// Json 返回标准JSON数据。
func Json(r *ghttp.Request, code int, msg string, data any) {
	// 构建响应结构，只在非空时设置字段
	response := JsonResponse{
		Code: code,
	}

	// 只有当msg不为空时才设置Msg字段
	if msg != "" {
		response.Msg = &msg
	}

	// 只有当data不为nil时才设置Data字段
	if data != nil {
		response.Data = data
	}

	r.Response.WriteJson(response)
}

// JsonExit 返回标准JSON数据并退出当前HTTP执行函数。
func JsonExit(r *ghttp.Request, code int, message string, data any) {
	Json(r, code, message, data)
	r.Exit()
}

// JsonExitI18n 带i18n支持的JSON响应
func JsonExitI18n(r *ghttp.Request, code gcode.Code, message string, data any) {
	ctx := r.Context()

	// 如果是错误消息，尝试翻译
	if code != gcode.CodeOK {
		message = service.I18N().T(ctx, message)
	}

	JsonExit(r, code.Code(), message, data)
}

// Success 成功响应
func Success(r *ghttp.Request, message string, data any) {
	JsonExitI18n(r, gcode.CodeOK, message, data)
}

// Error 错误响应
func Error(r *ghttp.Request, message string) {
	JsonExitI18n(r, gcode.CodeInternalError, message, nil)
}

// BadRequest 请求参数错误
func BadRequest(r *ghttp.Request, message string) {
	JsonExitI18n(r, gcode.CodeInvalidParameter, message, nil)
}

// Unauthorized 未授权
func Unauthorized(r *ghttp.Request, message string) {
	JsonExitI18n(r, gcode.CodeNotAuthorized, message, nil)
}

// Forbidden 权限不足
func Forbidden(r *ghttp.Request, message string) {
	JsonExitI18n(r, gcode.New(403, message, nil), message, nil)
}

// NotFound 未找到
func NotFound(r *ghttp.Request, message string) {
	JsonExitI18n(r, gcode.CodeNotFound, message, nil)
}

// InternalError 内部错误
func InternalError(r *ghttp.Request, message string) {
	JsonExitI18n(r, gcode.CodeInternalError, message, nil)
}

// HandleError 处理错误并返回国际化响应
func HandleError(r *ghttp.Request, err error) {
	ctx := r.Context()

	if err == nil {
		Success(r, "", nil)
		return
	}

	// 获取错误码和消息
	code := gerror.Code(err)
	if code == nil {
		code = gcode.CodeInternalError
	}

	message := err.Error()

	// 尝试翻译错误消息
	if message != "" {
		// 尝试直接翻译消息字符串
		message = service.I18N().T(ctx, message)
	}

	JsonExitI18n(r, code, message, nil)
}
