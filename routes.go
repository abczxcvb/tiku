package routes

import (
	"tiku/controllers"
	"tiku/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// SetupRoutes 设置路由
func SetupRoutes(app *fiber.App, db *gorm.DB) {
	// 用户控制器
	userController := controllers.NewUserController(db)

	// API路由组
	api := app.Group("/api")

	// 用户路由（无需认证）
	user := api.Group("/user")
	user.Post("/register", userController.Register)
	user.Post("/login", userController.Login)
	user.Post("/send-verification-code", userController.SendVerificationCode) // 不需要认证
	user.Get("/products", userController.GetProducts)                         // 添加获取商品列表接口

	// 需要认证的用户路由
	auth := user.Use(middleware.Protected())
	auth.Get("/info", userController.GetUserInfo)                // 获取用户信息
	auth.Post("/refresh-tktoken", userController.RefreshTkToken) // 刷新tktoken

	// 题目控制器
	questionController := controllers.NewQuestionController(db)

	// 题目路由组
	question := api.Group("/question")
	question.Get("/query", questionController.SearchQuestion) // 使用tktoken验证
	question.Get("/remaining", questionController.GetRemainingAPIs)



	// 在需要认证的用户路由部分添加
	auth.Post("/create-payment", userController.CreatePayment) // 创建支付订单

	// 在api路由组中添加（不需要认证）
	api.Post("/payment/notify", userController.PaymentNotify)   // 支付异步通知
	api.Get("/user/remaining", questionController.GetRemainingAPIs) // 通过tktoken查询剩余次数

	// 管理员路由组（需要认证和管理员权限）
	admin := api.Group("/admin")
	admin.Use(middleware.DatabaseMiddleware(db)) // 设置数据库实例
	admin.Use(middleware.Protected()) // 需要登录认证
	admin.Get("/tokens", controllers.GetAllTokens)           // 获取所有API tokens
	admin.Get("/tokens/:tokenType", controllers.GetToken)    // 获取指定类型的token
	admin.Post("/tokens", controllers.SetToken)             // 设置或更新token
	admin.Delete("/tokens/:tokenType", controllers.DeleteToken) // 删除token

}
