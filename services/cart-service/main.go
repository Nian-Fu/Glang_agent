// Package main 购物车服务
// 该服务负责管理用户的购物车功能，包括：
// - 查看购物车
// - 添加商品到购物车
// - 修改购物车商品数量
// - 删除购物车商品
// - 清空购物车
package main

// 导入所需的包
import (
	"glang_agent/common/config"     // 项目配置包
	"glang_agent/common/database"   // 数据库包
	"glang_agent/common/middleware" // 中间件包，提供认证功能
	"log"                           // Go标准库，日志输出
	"net/http"                      // Go标准库，HTTP功能

	"github.com/gin-gonic/gin" // Gin Web框架
)

// main 程序入口函数
func main() {
	// 加载配置文件
	config.LoadConfig()

	// 初始化数据库连接
	// 如果连接失败，程序会终止
	//
	// Go语法说明：
	// - if err := ...; err != nil 是Go的错误处理惯用模式
	// - := 在if语句中声明变量，该变量只在if块内有效
	// - 这种写法将变量声明和错误检查合并在一起
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 创建Gin引擎
	// Default() 包含Logger和Recovery中间件
	r := gin.Default()

	// CORS中间件配置
	// 允许跨域请求，这对于前后端分离的应用是必需的
	r.Use(func(c *gin.Context) {
		// 设置CORS响应头
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		// 处理预检请求
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 创建API路由组
	// 购物车服务的所有接口都需要用户认证
	api := r.Group("/api/v1")
	// 使用认证中间件
	// 这意味着所有购物车相关的请求都必须携带有效的JWT令牌
	api.Use(middleware.AuthMiddleware())
	{
		// 定义购物车相关路由
		// Go语法说明：
		// - GET/POST/PUT/DELETE 是HTTP方法
		// - 第一个参数是路由路径
		// - 第二个参数是处理函数
		// - :id 是路径参数，可以通过 c.Param("id") 获取
		api.GET("/cart", GetCart)               // 获取购物车列表
		api.POST("/cart", AddToCart)            // 添加商品到购物车
		api.PUT("/cart/:id", UpdateCartItem)    // 更新购物车项数量
		api.DELETE("/cart/:id", RemoveFromCart) // 删除购物车项
		api.DELETE("/cart", ClearCart)          // 清空购物车
	}

	// 启动HTTP服务器
	port := ":" + config.AppConfig.CartServicePort
	log.Printf("Cart Service starting on port %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
