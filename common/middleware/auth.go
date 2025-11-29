// Package middleware 中间件包
// 该包包含HTTP请求处理的中间件函数
// 中间件是在请求到达最终处理函数之前执行的函数，常用于认证、日志、跨域处理等
package middleware

// 导入所需的包
import (
	"glang_agent/common/utils" // 项目工具包，包含JWT处理函数
	"net/http"                 // Go标准库，提供HTTP状态码常量
	"strings"                  // Go标准库，提供字符串处理函数

	"github.com/gin-gonic/gin" // Gin Web框架
)

// AuthMiddleware 认证中间件
// 该函数返回一个Gin中间件处理函数，用于验证用户的JWT令牌
//
// Go语法说明：
// - gin.HandlerFunc 是Gin框架定义的处理函数类型
// - 返回函数的函数称为"高阶函数"或"闭包"
// - 这种模式允许中间件在创建时接收配置参数
//
// 工作流程：
// 1. 从请求头获取Authorization
// 2. 验证格式是否为 "Bearer <token>"
// 3. 解析并验证JWT令牌
// 4. 将用户信息存入上下文供后续处理使用
func AuthMiddleware() gin.HandlerFunc {
	// 返回一个匿名函数作为中间件处理函数
	// Go语法说明：
	// - func(c *gin.Context) 定义了一个匿名函数
	// - *gin.Context 是Gin的请求上下文，包含请求和响应的所有信息
	return func(c *gin.Context) {
		// 从HTTP请求头中获取Authorization字段
		// Authorization头的标准格式：Bearer <token>
		authHeader := c.GetHeader("Authorization")

		// 检查Authorization头是否存在
		if authHeader == "" {
			// 返回401未授权错误
			// Go语法说明：
			// - gin.H 是 map[string]interface{} 的简写，用于构建JSON响应
			// - interface{} 是空接口，可以存储任何类型的值
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			// Abort 停止后续中间件和处理函数的执行
			c.Abort()
			return // 返回，结束当前中间件的执行
		}

		// 分割Authorization头
		// 期望格式："Bearer <token>"
		// Go语法说明：
		// - strings.Split 将字符串按分隔符分割成切片（slice）
		// - 切片是Go中的动态数组，类似其他语言的List或ArrayList
		parts := strings.Split(authHeader, " ")

		// 验证格式
		// len(parts) 获取切片长度
		// parts[0] 访问切片第一个元素
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		// 获取token字符串（Bearer后面的部分）
		token := parts[1]

		// 解析并验证JWT令牌
		// ParseToken 返回解析后的Claims和可能的错误
		claims, err := utils.ParseToken(token)

		// 检查token是否有效
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// 将用户信息存入Gin上下文
		// Set 方法用于在请求的生命周期内存储键值对
		// 这些值可以在后续的处理函数中通过 Get 方法获取
		c.Set("user_id", claims.UserID)    // 存储用户ID
		c.Set("username", claims.Username) // 存储用户名

		// 调用下一个中间件或处理函数
		// Go语法说明：
		// - Next 是Gin中间件链的核心，它会执行后续的处理函数
		// - 如果不调用Next，请求处理会在这里停止
		c.Next()
	}
}
