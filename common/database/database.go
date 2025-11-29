// Package database 数据库包
// 该包负责数据库连接的初始化和管理
// 使用GORM作为ORM框架，支持自动迁移数据库表结构
package database

// 导入所需的包
import (
	"glang_agent/common/config" // 项目配置包，用于获取数据库连接信息
	"glang_agent/common/models" // 项目模型包，定义了所有数据库表对应的结构体

	"gorm.io/driver/mysql" // GORM的MySQL驱动
	"gorm.io/gorm"         // GORM ORM框架主包
	"gorm.io/gorm/logger"  // GORM日志包，用于配置SQL日志输出
)

// DB 全局数据库连接实例
// Go语法说明：
// - *gorm.DB 是GORM的数据库连接类型的指针
// - 使用全局变量可以在整个应用中共享同一个数据库连接池
// - GORM内部维护了连接池，不需要手动管理连接
var DB *gorm.DB

// InitDB 初始化数据库连接
// 返回值：error - 如果连接失败返回错误信息，成功返回nil
//
// Go语法说明：
// - error 是Go内置的错误接口类型
// - Go使用返回错误值的方式处理错误，而不是异常机制
// - 约定：如果函数可能失败，最后一个返回值应该是error类型
func InitDB() error {
	// 从配置中获取数据库连接字符串（DSN）
	dsn := config.GetDSN()

	// 声明错误变量
	// Go语法说明：
	// - var 用于声明变量
	// - Go是静态类型语言，变量声明后类型不可改变
	var err error

	// 使用GORM打开数据库连接
	// Go语法说明：
	// - := 是短变量声明，自动推断变量类型
	// - 这里重新赋值给包级变量DB，所以使用 = 而不是 :=
	// - gorm.Open 返回两个值：数据库连接和错误
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		// 配置GORM日志级别为Info，会打印所有SQL语句
		// 这在开发调试时很有用，生产环境可以改为logger.Silent
		Logger: logger.Default.LogMode(logger.Info),
	})

	// 检查连接是否成功
	// Go语法说明：
	// - if 语句不需要括号包围条件
	// - nil 是Go中的空值，类似其他语言的null
	if err != nil {
		return err // 连接失败，返回错误
	}

	// 禁用外键约束检查
	// 这是为了解决自动迁移时可能出现的外键冲突问题
	// Exec 方法用于执行原生SQL语句
	DB.Exec("SET FOREIGN_KEY_CHECKS=0")

	// 自动迁移数据库表结构
	// AutoMigrate 会根据模型结构体自动创建或更新数据库表
	// 它会：
	// - 创建不存在的表
	// - 添加缺失的列
	// - 创建缺失的索引
	// 注意：它不会删除列或索引，以保护数据安全
	//
	// Go语法说明：
	// - &models.User{} 创建一个User结构体的指针
	// - 可变参数函数可以接收任意数量的参数
	err = DB.AutoMigrate(
		&models.User{},        // 用户表
		&models.UserAddress{}, // 用户地址表
		&models.Category{},    // 商品分类表
		&models.Product{},     // 商品表
		&models.ProductSKU{},  // 商品SKU表（库存单位）
		&models.CartItem{},    // 购物车项表
		&models.Order{},       // 订单表
		&models.OrderItem{},   // 订单项表
		&models.Payment{},     // 支付记录表
	)

	// 重新启用外键约束检查
	DB.Exec("SET FOREIGN_KEY_CHECKS=1")

	// 处理迁移过程中的错误
	// 忽略索引重复错误（如果表已存在，这是正常的）
	if err != nil {
		// 检查是否是可以忽略的错误
		// Go语法说明：
		// - && 是逻辑与操作符
		// - || 是逻辑或操作符
		// - 字符串切片 [start:end] 获取子字符串
		if err.Error() != "" &&
			(err.Error()[:6] == "Error " &&
				(err.Error()[6:10] == "1061" || err.Error()[6:10] == "3780")) {
			// 错误码1061: 索引已存在
			// 错误码3780: 外键已存在
			// 这些错误可以安全忽略
			err = nil
		}
	}

	return err
}

// GetDB 获取数据库连接实例
// 返回值：*gorm.DB - 全局数据库连接实例
//
// 这是一个简单的getter函数，提供了访问全局DB变量的方式
// 虽然DB是公开的，但通过函数访问可以更好地封装，
// 便于将来添加额外逻辑（如连接检查、重连等）
func GetDB() *gorm.DB {
	return DB
}
