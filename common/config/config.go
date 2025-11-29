// Package config 配置包
// 该包负责加载和管理应用程序的所有配置信息
// 包括数据库连接、各服务端口、JWT设置等
package config

// 导入所需的包
import (
	"log" // log: Go标准库，用于日志输出
	"os"  // os: Go标准库，用于操作系统功能，如读取环境变量

	"github.com/joho/godotenv" // godotenv: 第三方库，用于从.env文件加载环境变量
)

// Config 结构体定义了应用程序所需的所有配置项
// Go语法说明：
// - struct 是Go中定义复合数据类型的关键字
// - 字段名首字母大写表示该字段是公开的（exported），可被其他包访问
// - 字段名首字母小写表示私有的（unexported），只能在当前包内访问
type Config struct {
	// 数据库相关配置
	DBHost     string // 数据库主机地址
	DBPort     string // 数据库端口号
	DBUser     string // 数据库用户名
	DBPassword string // 数据库密码
	DBName     string // 数据库名称

	// 微服务端口配置
	// 每个微服务运行在不同的端口上，实现服务隔离
	UserServicePort    string // 用户服务端口
	ProductServicePort string // 商品服务端口
	CartServicePort    string // 购物车服务端口
	OrderServicePort   string // 订单服务端口
	PaymentServicePort string // 支付服务端口
	APIGatewayPort     string // API网关端口（对外统一入口）

	// JWT (JSON Web Token) 相关配置
	// JWT用于用户身份验证和授权
	JWTSecret      string // JWT签名密钥，用于生成和验证token
	JWTExpireHours int    // JWT过期时间（小时）
}

// AppConfig 是全局配置实例
// Go语法说明：
// - var 用于声明变量
// - *Config 表示指向Config结构体的指针类型
// - 使用指针可以在不同函数间共享同一个配置实例，避免值拷贝
var AppConfig *Config

// LoadConfig 加载配置函数
// 该函数从.env文件和环境变量中读取配置，并初始化AppConfig
// Go语法说明：
// - func 是定义函数的关键字
// - 函数名首字母大写表示该函数是公开的，可被其他包调用
func LoadConfig() {
	// 尝试从.env文件加载环境变量
	// godotenv.Load() 会读取项目根目录下的.env文件
	err := godotenv.Load()
	if err != nil {
		// 如果.env文件不存在，打印提示信息但不终止程序
		// 这允许在生产环境中直接使用系统环境变量
		log.Println("No .env file found, using environment variables")
	}

	// 初始化AppConfig
	// Go语法说明：
	// - &Config{...} 创建一个Config结构体实例并返回其指针
	// - 这种语法称为"复合字面量"（composite literal）
	AppConfig = &Config{
		// 使用getEnv函数获取环境变量，如果不存在则使用默认值
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "ecommerce_db"),

		// 各微服务的默认端口配置
		UserServicePort:    getEnv("USER_SERVICE_PORT", "8001"),
		ProductServicePort: getEnv("PRODUCT_SERVICE_PORT", "8002"),
		CartServicePort:    getEnv("CART_SERVICE_PORT", "8003"),
		OrderServicePort:   getEnv("ORDER_SERVICE_PORT", "8004"),
		PaymentServicePort: getEnv("PAYMENT_SERVICE_PORT", "8005"),
		APIGatewayPort:     getEnv("API_GATEWAY_PORT", "8080"),

		// JWT配置
		JWTSecret:      getEnv("JWT_SECRET", "your-secret-key"),
		JWTExpireHours: 24, // token有效期24小时
	}
}

// getEnv 获取环境变量的辅助函数
// 参数：
//   - key: 环境变量名
//   - defaultValue: 当环境变量不存在时使用的默认值
//
// 返回值：
//   - string: 环境变量的值或默认值
//
// Go语法说明：
// - 函数名首字母小写表示该函数是私有的，只能在当前包内使用
// - 函数可以有多个参数和返回值
func getEnv(key, defaultValue string) string {
	// os.Getenv 从系统环境变量中获取指定key的值
	value := os.Getenv(key)
	// 如果值为空字符串，返回默认值
	if value == "" {
		return defaultValue
	}
	return value
}

// GetDSN 获取数据库连接字符串（Data Source Name）
// 返回值：MySQL数据库的DSN连接字符串
// DSN格式：username:password@tcp(host:port)/dbname?参数
//
// Go语法说明：
// - 字符串拼接使用 + 操作符
// - Go中字符串是不可变的，每次拼接都会创建新字符串
// - 对于大量字符串拼接，建议使用 strings.Builder 提高性能
func GetDSN() string {
	// 构建MySQL DSN字符串
	// 参数说明：
	// - charset=utf8mb4: 使用utf8mb4字符集，支持完整的Unicode（包括emoji）
	// - parseTime=True: 将MySQL的时间类型解析为Go的time.Time
	// - loc=Local: 使用本地时区
	return AppConfig.DBUser + ":" + AppConfig.DBPassword + "@tcp(" + AppConfig.DBHost + ":" + AppConfig.DBPort + ")/" + AppConfig.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
}
