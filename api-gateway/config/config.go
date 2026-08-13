package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	GatewayPort           string
	AuthServiceURL        string
	UserServiceURL        string
	ProductServiceURL     string
	CartServiceURL        string
	OrderServiceURL       string
	PaymentServiceURL     string
	NotificationServiceURL string
}


func LoadConfig() *Config{
	err := godotenv.Load()
	if err != nil{
		log.Println(".env file not found, using system environment variables")
	}

	return &Config{
		GatewayPort:            getEnv("GATEWAY_PORT", "8080"),
		AuthServiceURL:         getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
		UserServiceURL:         getEnv("USER_SERVICE_URL", "http://localhost:8082"),
		ProductServiceURL:      getEnv("PRODUCT_SERVICE_URL", "http://localhost:8083"),
		CartServiceURL:         getEnv("CART_SERVICE_URL", "http://localhost:8084"),
		OrderServiceURL:        getEnv("ORDER_SERVICE_URL", "http://localhost:8085"),
		PaymentServiceURL:      getEnv("PAYMENT_SERVICE_URL", "http://localhost:8086"),
		NotificationServiceURL: getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8087"),
	}
}


func getEnv(key string, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}