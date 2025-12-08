package middleware

import (
	"goframe-template-single/internal/utility/response"
	"mime"
	"net/http"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

const (
	contentTypeEventStream  = "text/event-stream"
	contentTypeOctetStream  = "application/octet-stream"
	contentTypeMixedReplace = "multipart/x-mixed-replace"
)

var (
	// streamContentType is the content types for stream response.
	streamContentType = []string{contentTypeEventStream, contentTypeOctetStream, contentTypeMixedReplace}
)

// Response is the default middleware handling handler response object and its error.
func (s *sMiddleware) Response(r *ghttp.Request) {
	r.Middleware.Next()

	// There's custom buffer content, it then exits current handler.
	if r.Response.BufferLength() > 0 || r.Response.Writer.BytesWritten() > 0 {
		// 检查是否是流式响应
		contentType := r.Response.Header().Get("Content-Type")
		mediaType, _, _ := mime.ParseMediaType(contentType)
		if slices.Contains(streamContentType, mediaType) {
			// 流式响应，不需要额外处理
			return
		}

		// 非流式响应的错误处理
		if !strings.Contains(contentType, "application/json") {
			// 获取已写入的内容
			buffer := r.Response.Buffer()

			// 检查是否是panic错误或者普通错误
			bufferStr := string(buffer)
			if strings.Contains(bufferStr, "exception recovered:") || r.Response.Status >= 500 {
				// 清空响应缓冲区
				r.Response.ClearBuffer()

				// 设置响应头为JSON格式
				r.Response.Header().Set("Content-Type", "application/json")

				// 提取错误消息
				msg := bufferStr
				if strings.Contains(bufferStr, "exception recovered:") {
					msg = bufferStr
				} else {
					msg = "Internal Server Error: " + bufferStr
				}

				// 返回标准的 JSON 错误响应
				response.JsonExit(r, 500, msg, nil)
			}
		}
		return
	}

	// It does not output common response content if it is stream response.
	mediaType, _, _ := mime.ParseMediaType(r.Response.Header().Get("Content-Type"))
	if slices.Contains(streamContentType, mediaType) {
		return
	}

	var (
		msg  string
		err  = r.GetError()
		res  = r.GetHandlerResponse()
		code = gerror.Code(err)
	)
	if err != nil {
		// 记录错误到专门的日志文件
		g.Log("exception").Error(r.Context(), err)

		if code == gcode.CodeNil {
			code = gcode.CodeInternalError
		}
		msg = err.Error()

		// 返回标准的 JSON 错误响应
		response.JsonExit(r, 500, msg, res)
	} else {
		if r.Response.Status > 0 && r.Response.Status != http.StatusOK {
			switch r.Response.Status {
			case http.StatusNotFound:
				code = gcode.CodeNotFound
			case http.StatusForbidden:
				code = gcode.CodeNotAuthorized
			case http.StatusInternalServerError:
				code = gcode.CodeInternalError
			default:
				code = gcode.CodeUnknown
			}
			// It creates an error as it can be retrieved by other middlewares.
			err = gerror.NewCode(code, msg)
			r.SetError(err)
		} else {
			code = gcode.CodeOK
		}
		// 使用自定义的成功消息，而不是GoFrame默认的message
		if code == gcode.CodeOK {
			msg = ""
		} else {
			msg = code.Message()
		}
	}

	response.Json(r, code.Code(), msg, res)
}
