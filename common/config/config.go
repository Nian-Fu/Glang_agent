package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	UserServicePort    string
	ProductServicePort string
	CartServicePort    string
	OrderServicePort   string
	PaymentServicePort string
	APIGatewayPort     string

	JWTSecret      string
	JWTExpireHours int
}

var AppConfig *Config

func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	AppConfig = &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "ecommerce_db"),

		UserServicePort:    getEnv("USER_SERVICE_PORT", "8001"),
		ProductServicePort: getEnv("PRODUCT_SERVICE_PORT", "8002"),
		CartServicePort:    getEnv("CART_SERVICE_PORT", "8003"),
		OrderServicePort:   getEnv("ORDER_SERVICE_PORT", "8004"),
		PaymentServicePort: getEnv("PAYMENT_SERVICE_PORT", "8005"),
		APIGatewayPort:     getEnv("API_GATEWAY_PORT", "8080"),

		JWTSecret:      getEnv("JWT_SECRET", "your-secret-key"),
		JWTExpireHours: 24,
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func GetDSN() string {
	return AppConfig.DBUser + ":" + AppConfig.DBPassword + "@tcp(" + AppConfig.DBHost + ":" + AppConfig.DBPort + ")/" + AppConfig.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
}
