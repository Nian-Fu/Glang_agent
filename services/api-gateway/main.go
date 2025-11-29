// Package main API网关服务
// API网关是微服务架构中的统一入口点
// 它负责：
// 1. 路由转发：将请求转发到对应的微服务
// 2. 负载均衡：分发请求到多个服务实例
// 3. 跨域处理：统一处理CORS
// 4. 静态文件服务：提供前端页面
package main

// 导入所需的包
import (
	"glang_agent/common/config" // 项目配置包
	"log"                       // Go标准库，用于日志输出
	"net/http"                  // Go标准库，提供HTTP客户端和服务端实现
	"net/http/httputil"         // Go标准库，提供HTTP工具函数，包括反向代理
	"net/url"                   // Go标准库，用于URL解析
	"os"                        // Go标准库，用于操作系统功能

	"github.com/gin-gonic/gin" // Gin Web框架
)

// main 程序入口函数
// Go语法说明：
// - 每个可执行程序必须有一个main包和main函数
// - main函数是程序的入口点，不接受参数也不返回值
// - 程序从main函数开始执行
func main() {
	// 加载配置
	// 这会读取.env文件或环境变量，初始化AppConfig
	config.LoadConfig()

	// 创建Gin引擎实例
	// gin.Default() 返回一个带有Logger和Recovery中间件的引擎
	// Logger中间件：记录每个请求的日志
	// Recovery中间件：从panic中恢复，防止程序崩溃
	//
	// Go语法说明：
	// - := 是短变量声明，自动推断类型
	// - 等价于 var r *gin.Engine = gin.Default()
	r := gin.Default()

	// 配置CORS（跨域资源共享）中间件
	// CORS是浏览器的安全机制，限制网页脚本访问不同源的资源
	// 中间件是在请求处理链中执行的函数
	//
	// Go语法说明：
	// - r.Use() 注册全局中间件
	// - func(c *gin.Context) 是匿名函数，定义了中间件的处理逻辑
	r.Use(func(c *gin.Context) {
		// 设置响应头，允许跨域请求
		// Access-Control-Allow-Origin: * 允许所有域名访问
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		// 允许携带凭证（cookies）
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		// 允许的请求头
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		// 允许的HTTP方法
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		// 处理预检请求（Preflight Request）
		// 浏览器在发送跨域请求前会先发送OPTIONS请求
		if c.Request.Method == "OPTIONS" {
			// 返回204 No Content状态码，表示成功但无内容返回
			c.AbortWithStatus(204)
			return
		}

		// 继续处理请求链中的下一个处理函数
		c.Next()
	})

	// 路由代理配置
	// 根据运行环境选择服务主机地址
	// 在Docker环境中使用服务名（如user-service）
	// 本地开发使用localhost
	serviceHost := os.Getenv("SERVICE_HOST")
	if serviceHost == "" {
		serviceHost = "localhost" // 默认使用localhost
	}

	// 创建API路由组
	// 所有API路由都以 /api/v1 为前缀
	// 这是RESTful API的版本控制最佳实践
	//
	// Go语法说明：
	// - r.Group() 创建路由组，共享相同的前缀和中间件
	// - {} 代码块用于组织路由定义，提高可读性
	api := r.Group("/api/v1")
	{
		// ========== 用户服务路由 ==========
		// 获取用户服务主机名（支持Docker和本地环境）
		userServiceName := os.Getenv("USER_SERVICE_HOST")
		if userServiceName == "" {
			userServiceName = serviceHost
		}
		// 解析用户服务URL
		// url.Parse 将字符串解析为URL结构体
		userServiceURL, _ := url.Parse("http://" + userServiceName + ":" + config.AppConfig.UserServicePort)
		// 注册用户服务相关路由
		// Any 方法匹配所有HTTP方法（GET, POST, PUT, DELETE等）
		api.Any("/register", createProxy(userServiceURL))        // 用户注册
		api.Any("/login", createProxy(userServiceURL))           // 用户登录
		api.Any("/profile", createProxy(userServiceURL))         // 用户资料
		api.Any("/addresses", createProxy(userServiceURL))       // 地址列表
		api.Any("/addresses/*path", createProxy(userServiceURL)) // 地址详情（*path匹配任意路径）

		// ========== 商品服务路由 ==========
		productServiceName := os.Getenv("PRODUCT_SERVICE_HOST")
		if productServiceName == "" {
			productServiceName = serviceHost
		}
		productServiceURL, _ := url.Parse("http://" + productServiceName + ":" + config.AppConfig.ProductServicePort)
		api.Any("/categories", createProxy(productServiceURL))       // 分类列表
		api.Any("/categories/*path", createProxy(productServiceURL)) // 分类详情
		api.Any("/products", createProxy(productServiceURL))         // 商品列表
		api.Any("/products/*path", createProxy(productServiceURL))   // 商品详情

		// ========== 购物车服务路由 ==========
		cartServiceName := os.Getenv("CART_SERVICE_HOST")
		if cartServiceName == "" {
			cartServiceName = serviceHost
		}
		cartServiceURL, _ := url.Parse("http://" + cartServiceName + ":" + config.AppConfig.CartServicePort)
		api.Any("/cart", createProxy(cartServiceURL))       // 购物车操作
		api.Any("/cart/*path", createProxy(cartServiceURL)) // 购物车项操作

		// ========== 订单服务路由 ==========
		orderServiceName := os.Getenv("ORDER_SERVICE_HOST")
		if orderServiceName == "" {
			orderServiceName = serviceHost
		}
		orderServiceURL, _ := url.Parse("http://" + orderServiceName + ":" + config.AppConfig.OrderServicePort)
		api.Any("/orders", createProxy(orderServiceURL))       // 订单列表
		api.Any("/orders/*path", createProxy(orderServiceURL)) // 订单详情

		// ========== 支付服务路由 ==========
		paymentServiceName := os.Getenv("PAYMENT_SERVICE_HOST")
		if paymentServiceName == "" {
			paymentServiceName = serviceHost
		}
		paymentServiceURL, _ := url.Parse("http://" + paymentServiceName + ":" + config.AppConfig.PaymentServicePort)
		api.Any("/payments", createProxy(paymentServiceURL))       // 支付列表
		api.Any("/payments/*path", createProxy(paymentServiceURL)) // 支付详情
	}

	// 静态文件服务配置
	// 提供前端页面和静态资源
	// Static 方法将URL路径映射到文件系统目录
	r.Static("/static", "./web/static")                       // 静态资源（CSS、JS、图片等）
	r.StaticFile("/", "./web/templates/index.html")           // 根路径返回首页
	r.StaticFile("/index.html", "./web/templates/index.html") // index.html也返回首页

	// 启动HTTP服务器
	// 构建端口字符串，格式为 ":8080"
	port := ":" + config.AppConfig.APIGatewayPort
	// 打印启动日志
	log.Printf("API Gateway starting on port %s", port)
	// 启动服务器并监听指定端口
	// ListenAndServe 是阻塞调用，会一直运行直到出错
	if err := http.ListenAndServe(port, r); err != nil {
		// 如果启动失败，打印错误并退出程序
		// log.Fatal 相当于 log.Print + os.Exit(1)
		log.Fatal("Failed to start server:", err)
	}
}

// createProxy 创建反向代理处理函数
// 反向代理将客户端请求转发到后端服务，并将响应返回给客户端
// 客户端不知道请求被转发了，这实现了服务的透明代理
//
// 参数：
//   - target: 目标服务的URL
//
// 返回值：
//   - gin.HandlerFunc: Gin处理函数
//
// Go语法说明：
// - 这是一个高阶函数，返回另一个函数
// - 返回的函数会被Gin框架调用来处理HTTP请求
func createProxy(target *url.URL) gin.HandlerFunc {
	// 返回一个匿名函数作为处理函数
	return func(c *gin.Context) {
		// 创建单主机反向代理
		// NewSingleHostReverseProxy 创建一个将请求转发到指定主机的代理
		proxy := httputil.NewSingleHostReverseProxy(target)

		// 自定义Director函数
		// Director函数在请求被发送到后端服务之前修改请求
		//
		// Go语法说明：
		// - proxy.Director 是一个函数类型的字段
		// - 我们用自定义函数替换默认的Director
		proxy.Director = func(req *http.Request) {
			// 保留原始请求的所有头信息
			// 这确保认证信息（如Authorization头）能传递到后端服务
			req.Header = c.Request.Header
			// 设置目标主机
			req.Host = target.Host
			// 设置URL的各个部分
			req.URL.Scheme = target.Scheme            // 协议（http或https）
			req.URL.Host = target.Host                // 主机和端口
			req.URL.Path = c.Request.URL.Path         // 请求路径
			req.URL.RawQuery = c.Request.URL.RawQuery // 查询参数
		}

		// 执行代理请求
		// ServeHTTP 将请求转发到后端服务，并将响应写回客户端
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
