// Package main 订单服务
// 该服务负责管理订单相关功能，包括：
// - 创建订单（从购物车结算）
// - 查看订单列表
// - 查看订单详情
// - 取消订单
//
// 订单状态流转：
// 待支付(0) -> 待发货(1) -> 待收货(2) -> 已完成(3)
//
//	-> 已取消(4)
package main

// 导入所需的包
import (
	"glang_agent/common/config"     // 项目配置包
	"glang_agent/common/database"   // 数据库包
	"glang_agent/common/middleware" // 中间件包
	"log"                           // 日志包
	"net/http"                      // HTTP包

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
	// 所有订单操作都需要用户认证
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		// 订单相关路由
		api.POST("/orders", CreateOrder)           // 创建订单
		api.GET("/orders", GetOrders)              // 获取订单列表
		api.GET("/orders/:id", GetOrder)           // 获取订单详情
		api.PUT("/orders/:id/cancel", CancelOrder) // 取消订单
	}

	// 启动服务器
	port := ":" + config.AppConfig.OrderServicePort
	log.Printf("Order Service starting on port %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
