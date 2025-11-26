package main

import (
	"glang_agent/common/config"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()

	r := gin.Default()

	// CORS middleware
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

	// 路由代理
	// 在 Docker 环境中使用服务名，本地开发使用 localhost
	serviceHost := os.Getenv("SERVICE_HOST")
	if serviceHost == "" {
		serviceHost = "localhost"
	}

	api := r.Group("/api/v1")
	{
		// 用户服务
		userServiceName := os.Getenv("USER_SERVICE_HOST")
		if userServiceName == "" {
			userServiceName = serviceHost
		}
		userServiceURL, _ := url.Parse("http://" + userServiceName + ":" + config.AppConfig.UserServicePort)
		api.Any("/register", createProxy(userServiceURL))
		api.Any("/login", createProxy(userServiceURL))
		api.Any("/profile", createProxy(userServiceURL))
		api.Any("/addresses", createProxy(userServiceURL))
		api.Any("/addresses/*path", createProxy(userServiceURL))

		// 商品服务
		productServiceName := os.Getenv("PRODUCT_SERVICE_HOST")
		if productServiceName == "" {
			productServiceName = serviceHost
		}
		productServiceURL, _ := url.Parse("http://" + productServiceName + ":" + config.AppConfig.ProductServicePort)
		api.Any("/categories", createProxy(productServiceURL))
		api.Any("/categories/*path", createProxy(productServiceURL))
		api.Any("/products", createProxy(productServiceURL))
		api.Any("/products/*path", createProxy(productServiceURL))

		// 购物车服务
		cartServiceName := os.Getenv("CART_SERVICE_HOST")
		if cartServiceName == "" {
			cartServiceName = serviceHost
		}
		cartServiceURL, _ := url.Parse("http://" + cartServiceName + ":" + config.AppConfig.CartServicePort)
		api.Any("/cart", createProxy(cartServiceURL))
		api.Any("/cart/*path", createProxy(cartServiceURL))

		// 订单服务
		orderServiceName := os.Getenv("ORDER_SERVICE_HOST")
		if orderServiceName == "" {
			orderServiceName = serviceHost
		}
		orderServiceURL, _ := url.Parse("http://" + orderServiceName + ":" + config.AppConfig.OrderServicePort)
		api.Any("/orders", createProxy(orderServiceURL))
		api.Any("/orders/*path", createProxy(orderServiceURL))

		// 支付服务
		paymentServiceName := os.Getenv("PAYMENT_SERVICE_HOST")
		if paymentServiceName == "" {
			paymentServiceName = serviceHost
		}
		paymentServiceURL, _ := url.Parse("http://" + paymentServiceName + ":" + config.AppConfig.PaymentServicePort)
		api.Any("/payments", createProxy(paymentServiceURL))
		api.Any("/payments/*path", createProxy(paymentServiceURL))
	}

	// 静态文件服务（前端）
	// 支持从项目根目录或容器内路径加载
	r.Static("/static", "./web/static")
	r.StaticFile("/", "./web/templates/index.html")
	r.StaticFile("/index.html", "./web/templates/index.html")

	port := ":" + config.AppConfig.APIGatewayPort
	log.Printf("API Gateway starting on port %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func createProxy(target *url.URL) gin.HandlerFunc {
	return func(c *gin.Context) {
		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.Director = func(req *http.Request) {
			req.Header = c.Request.Header
			req.Host = target.Host
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = c.Request.URL.Path
			req.URL.RawQuery = c.Request.URL.RawQuery
		}
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
