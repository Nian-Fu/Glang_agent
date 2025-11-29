// Package utils 工具包
// 本文件包含密码处理相关的函数
// 使用bcrypt算法进行密码哈希，这是目前最安全的密码哈希算法之一
package utils

// 导入bcrypt包
// golang.org/x/crypto 是Go的扩展加密库
// bcrypt 提供了安全的密码哈希功能
import "golang.org/x/crypto/bcrypt"

// HashPassword 对密码进行哈希处理
// 参数：
//   - password: 原始密码字符串
//
// 返回值：
//   - string: 哈希后的密码字符串
//   - error: 如果哈希失败返回错误
//
// bcrypt算法特点：
// 1. 自动生成盐值（salt），无需手动管理
// 2. 计算成本可调，可以随硬件发展增加计算难度
// 3. 输出包含算法版本、成本因子、盐值和哈希值
// 4. 相同密码每次哈希结果不同（因为盐值不同）
//
// Go语法说明：
// - []byte(password) 将字符串转换为字节切片
// - string(bytes) 将字节切片转换为字符串
// - 这种转换是Go中处理字符串和二进制数据的常见模式
func HashPassword(password string) (string, error) {
	// GenerateFromPassword 生成密码哈希
	// 参数1: 密码的字节切片
	// 参数2: 成本因子（cost），决定计算复杂度
	// bcrypt.DefaultCost 默认值为10，表示2^10次迭代
	// 成本越高越安全，但计算时间也越长
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	// 返回哈希字符串和可能的错误
	return string(bytes), err
}

// CheckPasswordHash 验证密码是否匹配哈希值
// 参数：
//   - password: 用户输入的原始密码
//   - hash: 数据库中存储的哈希值
//
// 返回值：
//   - bool: true表示密码正确，false表示密码错误
//
// 验证过程：
// 1. 从hash中提取盐值和成本因子
// 2. 使用相同的盐值和成本因子对输入密码进行哈希
// 3. 比较两个哈希值是否相同
//
// 安全说明：
// - bcrypt.CompareHashAndPassword 使用恒定时间比较
// - 这可以防止时序攻击（timing attack）
func CheckPasswordHash(password, hash string) bool {
	// CompareHashAndPassword 比较密码和哈希
	// 如果匹配返回nil，不匹配返回错误
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	// err == nil 表示密码正确
	return err == nil
}
