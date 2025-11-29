// Package main 用户服务
// 该服务负责用户相关功能的管理，包括：
// - 用户注册
// - 用户登录
// - 用户资料管理
// - 收货地址管理
//
// 这是电商系统的核心服务之一，提供用户身份认证和信息管理功能
package main

// 导入所需的包
import (
	"glang_agent/common/config"                  // 配置包
	"glang_agent/common/database"                // 数据库包
	"glang_agent/common/middleware"              // 中间件包
	"glang_agent/services/user-service/handlers" // 用户处理函数包
	"log"                                        // 日志包
	"net/http"                                   // HTTP包

	"github.com/gin-gonic/gin" // Gin框架
)

// main 程序入口函数
func main() {
	// 加载配置
	config.LoadConfig()

	// 初始化数据库连接
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 创建Gin引擎
	r := gin.Default()

	// CORS中间件
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API路由组
	api := r.Group("/api/v1")
	{
		// 公开接口（不需要认证）
		// 这些接口允许未登录用户访问
		api.POST("/register", handlers.Register) // 用户注册
		api.POST("/login", handlers.Login)       // 用户登录

		// 需要认证的接口
		// 创建一个新的路由组，应用认证中间件
		// Go语法说明：
		// - api.Group("") 创建一个子路由组，继承父组的路径前缀
		// - Use 方法添加中间件，只对该组的路由生效
		auth := api.Group("")
		auth.Use(middleware.AuthMiddleware())
		{
			// 用户资料相关
			auth.GET("/profile", handlers.GetProfile)    // 获取用户资料
			auth.PUT("/profile", handlers.UpdateProfile) // 更新用户资料

			// 收货地址相关
			auth.GET("/addresses", handlers.GetAddresses)         // 获取地址列表
			auth.POST("/addresses", handlers.CreateAddress)       // 创建新地址
			auth.PUT("/addresses/:id", handlers.UpdateAddress)    // 更新地址
			auth.DELETE("/addresses/:id", handlers.DeleteAddress) // 删除地址
		}
	}

	// 启动服务器
	port := ":" + config.AppConfig.UserServicePort
	log.Printf("User Service starting on port %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
