// Package main 支付服务
// 该服务负责处理支付相关功能，包括：
// - 创建支付单
// - 查询支付状态
// - 确认支付（模拟支付成功）
//
// 支付状态说明：
// - 0: 待支付
// - 1: 已支付
// - 2: 支付失败
// - 3: 已退款
//
// 支持的支付方式：
// - alipay: 支付宝
// - wechat: 微信支付
// - balance: 余额支付
package main

// 导入所需的包
import (
	"glang_agent/common/config"     // 配置包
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

	// 初始化数据库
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
	// 所有支付操作都需要用户认证
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		api.POST("/payments", CreatePayment)              // 创建支付单
		api.GET("/payments/:id", GetPayment)              // 查询支付状态
		api.POST("/payments/:id/confirm", ConfirmPayment) // 确认支付
	}

	// 启动服务器
	port := ":" + config.AppConfig.PaymentServicePort
	log.Printf("Payment Service starting on port %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
