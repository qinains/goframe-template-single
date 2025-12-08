package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/goai"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gfile"

	"goframe-template-single/internal/controller/auth"
	"goframe-template-single/internal/controller/cache"
	"goframe-template-single/internal/controller/cart"
	"goframe-template-single/internal/controller/casbin"
	"goframe-template-single/internal/controller/config"
	"goframe-template-single/internal/controller/cron"
	"goframe-template-single/internal/controller/email"
	"goframe-template-single/internal/controller/i18n"
	"goframe-template-single/internal/controller/inventory_alert"
	"goframe-template-single/internal/controller/order"
	"goframe-template-single/internal/controller/product"
	"goframe-template-single/internal/controller/review"
	"goframe-template-single/internal/controller/shipping"
	"goframe-template-single/internal/controller/sms"
	"goframe-template-single/internal/service"
	"goframe-template-single/internal/utility/response"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			// 初始化时间工具
			if err := initTimeUtil(ctx); err != nil {
				g.Log().Errorf(ctx, "Failed to initialize time util: %v", err)
				return err
			}

			s := g.Server()

			// 公开路由组 - 不需要权限验证
			s.Group("/api/v1", func(group *ghttp.RouterGroup) {
				group.Middleware(service.Middleware().I18n)
				group.Middleware(service.Middleware().Response)

				// 不需要登录 - 认证相关
				group.Bind(
					auth.NewV1().Login,
					auth.NewV1().Register,
					auth.NewV1().Token,
					email.NewV1(),
					sms.NewV1(),
					i18n.NewV1(),
				)

				// 产品公开接口（不需要登录就能查看）
				group.Bind(
					product.NewV1().ListProduct,
					product.NewV1().GetProduct,
					product.NewV1().ProductSearch,
					product.NewV1().ProductRecommend,
					product.NewV1().ProductStatistics,
					product.NewV1().ListProductCategory,
				)

				// 评论公开接口（不需要登录就能查看）
				group.Bind(
					review.NewV1().GetReviewList,
					review.NewV1().GetReviewStats,
				)
			})

			// 一般用户路由组 - 只需要JWT Token验证
			s.Group("/api/v1", func(group *ghttp.RouterGroup) {
				group.Middleware(service.Middleware().I18n)
				group.Middleware(service.Middleware().Response)
				group.Middleware(service.Middleware().Token)

				// 一般用户API - 只需要登录，不需要特殊权限
				group.Bind(
					auth.NewV1().GetProfile,          // 获取用户信息
					cart.NewV1(),                     // 购物车相关
					order.NewV1(),                    // 订单相关（一般用户）
					shipping.NewV1(),                 // 物流查询（一般用户）
					review.NewV1().CreateReview,      // 创建评价
					review.NewV1().GetMyReviews,      // 获取我的评价
					review.NewV1().UpdateReview,      // 更新评价
					review.NewV1().DeleteReview,      // 删除评价
					review.NewV1().MarkReviewHelpful, // 标记评价有帮助
					review.NewV1().ReportReview,      // 举报评价
				)
			})

			// 后台管理用户路由组 - 需要JWT Token + Casbin权限验证
			s.Group("/api/v1/admin", func(group *ghttp.RouterGroup) {
				group.Middleware(service.Middleware().I18n)
				group.Middleware(service.Middleware().Response)
				group.Middleware(service.Middleware().Token)
				group.Middleware(service.Middleware().Casbin)

				// 后台管理API - 需要登录+特殊权限
				group.Bind(
					config.NewV1(),                        // 系统配置管理
					casbin.NewV1(),                        // 权限管理
					product.NewV1().CreateProduct,         // 商品创建
					product.NewV1().UpdateProduct,         // 商品更新
					product.NewV1().DeleteProduct,         // 商品删除
					product.NewV1().UpdateProductStatus,   // 商品状态更新
					product.NewV1().CreateProductCategory, // 分类创建

					// 评论管理API
					review.NewV1().AdminReviewList,       // 管理员获取评价列表
					review.NewV1().AdminReviewApproval,   // 管理员审核评价
					review.NewV1().AdminReviewReply,      // 管理员回复评价
					review.NewV1().AdminReviewReportList, // 管理员获取举报列表
					review.NewV1().AdminProcessReport,    // 管理员处理举报

					// 库存预警管理API
					inventory_alert.NewV1().GetInventoryOverview,        // 获取库存概览
					inventory_alert.NewV1().GetInventoryAlertList,       // 获取库存预警列表
					inventory_alert.NewV1().CreateInventoryAlert,        // 创建库存预警
					inventory_alert.NewV1().UpdateInventoryAlert,        // 更新库存预警
					inventory_alert.NewV1().DeleteInventoryAlert,        // 删除库存预警
					inventory_alert.NewV1().GetInventoryAlert,           // 获取库存预警详情
					inventory_alert.NewV1().TriggerInventoryAlert,       // 手动触发库存预警
					inventory_alert.NewV1().ProcessInventoryAlert,       // 处理库存预警
					inventory_alert.NewV1().BatchProcessInventoryAlerts, // 批量处理库存预警
					inventory_alert.NewV1().CheckStockLevels,            // 检查库存水平
					inventory_alert.NewV1().GetInventoryMetrics,         // 获取库存指标
					inventory_alert.NewV1().GetStockMovementHistory,     // 获取库存变动历史
					inventory_alert.NewV1().GetInventoryStatistics,      // 获取库存统计

					// 缓存管理API
					cache.NewV1(),
				)
			})

			// 定时任务系统路由组 - 特殊路径 /api/cron/v1
			s.Group("/api/cron/v1", func(group *ghttp.RouterGroup) {
				group.Middleware(service.Middleware().I18n)
				group.Middleware(service.Middleware().Response)
				// 定时任务系统可以配置是否需要Token验证
				// group.Middleware(service.Middleware().Token)
				// group.Middleware(service.Middleware().Casbin)

				// 定时任务系统API
				group.Bind(
					cron.NewV1(),
				)
			})

			// 配置openAPI
			s.SetSwaggerUITemplate(MySwaggerUITemplate())
			oai := s.GetOpenApi()
			oai.Info.Title = `goframe-template-single API 手册`
			oai.Config.CommonResponse = response.JsonResponse{}
			oai.Config.CommonResponseDataField = `Data`

			// 添加安全定义
			if oai.Components.SecuritySchemes == nil {
				oai.Components.SecuritySchemes = make(goai.SecuritySchemes)
			}
			oai.Components.SecuritySchemes["Authorization"] = goai.SecuritySchemeRef{
				Value: &goai.SecurityScheme{
					Type:         "http",
					Scheme:       "bearer",
					BearerFormat: "JWT",
					Description:  "Bearer Token",
				},
			}

			// 启动定时任务服务
			service.Cron().Start(ctx)

			s.Run()
			return nil
		},
	}
)

// MySwaggerUITemplate 返回 Swagger UI 的 HTML 模板
func MySwaggerUITemplate() string {
	// 读取 swagger.html 文件内容，使用相对于项目根目录的路径
	templatePath := gfile.Join(gfile.Pwd(), "resource", "template", "swagger.html")
	if !gfile.Exists(templatePath) {
		g.Log().Error(context.Background(), "Swagger template file not found:", templatePath)
		// 返回基本的错误页面
		return `<!DOCTYPE html>
<html>
<head>
    <title>Swagger UI Error</title>
</head>
<body>
    <h1>Swagger UI Template Error</h1>
    <p>Swagger template file not found at: ` + templatePath + `</p>
</body>
</html>`
	}

	content := gfile.GetContents(templatePath)
	if content == "" {
		g.Log().Error(context.Background(), "Swagger template file is empty:", templatePath)
		// 返回基本的错误页面
		return `<!DOCTYPE html>
<html>
<head>
    <title>Swagger UI Error</title>
</head>
<body>
    <h1>Swagger UI Template Error</h1>
    <p>Swagger template file is empty: ` + templatePath + `</p>
</body>
</html>`
	}

	return content
}
