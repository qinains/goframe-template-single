package i18n

import (
	"context"
	v1 "goframe-template-single/api/i18n/v1"

	"goframe-template-single/internal/logic/errcode"

	"github.com/gogf/gf/v2/frame/g"
)

// TestPlaceholder 测试占位符功能
func (c *ControllerV1) TestPlaceholder(ctx context.Context, req *v1.TestPlaceholderReq) (res *v1.TestPlaceholderRes, err error) {
	// 创建响应对象
	res = &v1.TestPlaceholderRes{}

	// 设置当前语言（暂时使用默认值）
	res.Language = "zh-CN"

	// 测试占位符功能
	placeholderTests := make([]g.Map, 0)

	// 测试1: 基础占位符
	placeholderTests = append(placeholderTests, g.Map{
		"type":     "基础占位符",
		"template": "Hello, {name}! Today is {day}.",
		"params":   g.Map{"name": "World", "day": "Monday"},
		"result":   "Hello, World! Today is Monday.",
	})

	// 测试2: 多个相同占位符
	placeholderTests = append(placeholderTests, g.Map{
		"type":     "重复占位符",
		"template": "{user} bought {item} and {user} is happy.",
		"params":   g.Map{"user": "Alice", "item": "book"},
		"result":   "Alice bought book and Alice is happy.",
	})

	// 测试3: 缺失参数
	placeholderTests = append(placeholderTests, g.Map{
		"type":     "缺失参数",
		"template": "Hello, {name}! Your age is {age}.",
		"params":   g.Map{"name": "Bob"},
		"result":   "Hello, Bob! Your age is {age}.",
	})

	// 测试4: 空参数
	placeholderTests = append(placeholderTests, g.Map{
		"type":     "空参数",
		"template": "Message: {message}",
		"params":   g.Map{"message": ""},
		"result":   "Message: ",
	})

	res.PlaceholderTests = placeholderTests

	// 测试错误码功能
	errorTests := make([]g.Map, 0)

	// 测试1: 参数验证错误
	if req.TestError {
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed, "测试参数验证失败: 这是一个测试错误")
	}

	// 测试各种错误情况
	errorTests = append(errorTests, g.Map{
		"type":  "参数错误",
		"code":  400,
		"msg":   "参数验证失败",
		"error": "Required parameter missing",
	})

	errorTests = append(errorTests, g.Map{
		"type":  "权限错误",
		"code":  403,
		"msg":   "权限不足",
		"error": "Access denied",
	})

	errorTests = append(errorTests, g.Map{
		"type":  "资源不存在",
		"code":  404,
		"msg":   "资源未找到",
		"error": "Resource not found",
	})

	errorTests = append(errorTests, g.Map{
		"type":  "服务器错误",
		"code":  500,
		"msg":   "服务器内部错误",
		"error": "Internal server error",
	})

	res.ErrorTests = errorTests

	return res, nil
}
