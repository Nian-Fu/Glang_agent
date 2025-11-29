// Package main 商品服务
// 该服务负责商品和分类的管理，包括：
// - 商品分类的查询
// - 商品列表的查询（支持分页、排序、筛选）
// - 商品详情的查询
// - 商品搜索功能
//
// 这是一个公开服务，大部分接口不需要用户认证
package main

// 导入所需的包
import (
	"glang_agent/common/config"   // 配置包
	"glang_agent/common/database" // 数据库包
	"log"                         // 日志包
	"net/http"                    // HTTP包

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
	// 商品服务的接口是公开的，需要支持跨域访问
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
	// 商品服务的接口不需要认证，所以没有使用AuthMiddleware
	api := r.Group("/api/v1")
	{
		// 分类相关路由
		api.GET("/categories", GetCategories)   // 获取分类列表
		api.GET("/categories/:id", GetCategory) // 获取分类详情

		// 商品相关路由
		api.GET("/products", GetProducts)           // 获取商品列表（支持分页、排序、筛选）
		api.GET("/products/:id", GetProduct)        // 获取商品详情
		api.GET("/products/search", SearchProducts) // 搜索商品
	}

	// 启动服务器
	port := ":" + config.AppConfig.ProductServicePort
	log.Printf("Product Service starting on port %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
