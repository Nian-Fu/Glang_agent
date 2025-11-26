package database

import (
	"glang_agent/common/config"
	"glang_agent/common/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() error {
	dsn := config.GetDSN()

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return err
	}

	// 禁用外键约束检查（解决迁移时的外键冲突问题）
	DB.Exec("SET FOREIGN_KEY_CHECKS=0")

	// 自动迁移（忽略已存在的索引错误）
	err = DB.AutoMigrate(
		&models.User{},
		&models.UserAddress{},
		&models.Category{},
		&models.Product{},
		&models.ProductSKU{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
		&models.Payment{},
	)

	// 重新启用外键约束检查
	DB.Exec("SET FOREIGN_KEY_CHECKS=1")

	// 忽略索引重复错误（如果表已存在，这是正常的）
	if err != nil {
		// 检查是否是索引重复错误
		if err.Error() != "" &&
			(err.Error()[:6] == "Error " &&
				(err.Error()[6:10] == "1061" || err.Error()[6:10] == "3780")) {
			// 索引或外键已存在，忽略错误
			err = nil
		}
	}

	return err
}

func GetDB() *gorm.DB {
	return DB
}
