// Package utils 工具包
// 该包提供各种通用工具函数
// 本文件包含JWT（JSON Web Token）相关的生成和解析函数
package utils

// 导入所需的包
import (
	"glang_agent/common/config" // 项目配置包，获取JWT密钥和过期时间
	"time"                      // Go标准库，用于时间处理

	"github.com/golang-jwt/jwt/v5" // JWT库，用于生成和解析JWT令牌
)

// Claims 自定义JWT声明结构体
// JWT令牌由三部分组成：Header（头部）、Payload（载荷）、Signature（签名）
// Claims定义了Payload中包含的数据
//
// Go语法说明 - 结构体嵌入（Embedding）：
// - jwt.RegisteredClaims 被嵌入到Claims结构体中
// - 嵌入的结构体的字段和方法会被"提升"到外层结构体
// - 这是Go实现"组合优于继承"的方式
type Claims struct {
	UserID               uint64 `json:"user_id"`  // 用户ID，自定义字段
	Username             string `json:"username"` // 用户名，自定义字段
	jwt.RegisteredClaims        // 嵌入标准声明（包含过期时间、签发时间等）
}

// GenerateToken 生成JWT令牌
// 参数：
//   - userID: 用户ID
//   - username: 用户名
//
// 返回值：
//   - string: 生成的JWT令牌字符串
//   - error: 如果生成失败返回错误
//
// Go语法说明：
// - 函数可以返回多个值，这是Go的特色之一
// - 约定：最后一个返回值通常是error类型
func GenerateToken(userID uint64, username string) (string, error) {
	// 计算token过期时间
	// time.Now() 获取当前时间
	// Add() 方法添加一段时间间隔
	// time.Duration 是时间间隔类型
	// time.Hour 是一小时的常量
	expirationTime := time.Now().Add(time.Duration(config.AppConfig.JWTExpireHours) * time.Hour)

	// 创建Claims实例
	// Go语法说明：
	// - &Claims{...} 创建Claims结构体并返回其指针
	// - 结构体字面量可以指定字段名赋值
	claims := &Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			// ExpiresAt: token过期时间
			// jwt.NewNumericDate 将time.Time转换为JWT规范的时间格式
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			// IssuedAt: token签发时间
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}

	// 创建JWT令牌对象
	// jwt.NewWithClaims 创建一个新的token
	// jwt.SigningMethodHS256 指定签名算法为HMAC SHA-256
	// HMAC是一种对称加密算法，使用相同的密钥进行签名和验证
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名并返回token字符串
	// SignedString 使用提供的密钥对token进行签名
	// []byte(...) 将字符串转换为字节切片
	// Go中字符串和[]byte可以相互转换
	return token.SignedString([]byte(config.AppConfig.JWTSecret))
}

// ParseToken 解析并验证JWT令牌
// 参数：
//   - tokenString: JWT令牌字符串
//
// 返回值：
//   - *Claims: 解析出的声明信息
//   - error: 如果解析或验证失败返回错误
//
// 解析过程：
// 1. 解码token的三个部分
// 2. 验证签名是否正确
// 3. 检查token是否过期
// 4. 返回Claims数据
func ParseToken(tokenString string) (*Claims, error) {
	// 创建空的Claims实例用于接收解析结果
	claims := &Claims{}

	// 解析token
	// jwt.ParseWithClaims 解析token并将payload填充到claims
	// 第三个参数是一个回调函数，用于提供验证签名的密钥
	//
	// Go语法说明 - 匿名函数/闭包：
	// - func(token *jwt.Token) (interface{}, error) 定义了一个匿名函数
	// - 这个函数在解析过程中被调用，用于获取验证密钥
	// - interface{} 是空接口，可以表示任何类型
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// 返回用于验证签名的密钥
		// 必须与生成token时使用的密钥相同
		return []byte(config.AppConfig.JWTSecret), nil
	})

	// 检查解析是否出错
	if err != nil {
		return nil, err
	}

	// 检查token是否有效
	// token.Valid 会检查：
	// - 签名是否正确
	// - token是否过期
	// - 其他标准验证
	if !token.Valid {
		// 返回签名无效错误
		return nil, jwt.ErrSignatureInvalid
	}

	// 返回解析出的claims
	return claims, nil
}
