package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"micro-shop/order-service/internal/models"
	"micro-shop/order-service/internal/repository"
	"micro-shop/order-service/internal/service"
	"micro-shop/order-service/internal/transport"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Ждем готовности зависимостей
	time.Sleep(5 * time.Second)

	// Подключение к БД
	dbHost := getEnv("DB_HOST", "order-db")
	dbUser := getEnv("DB_USER", "orderuser")
	dbPassword := getEnv("DB_PASSWORD", "orderpass")
	dbName := getEnv("DB_NAME", "orderdb")
	dbPort := getEnv("DB_PORT", "5432")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		dbHost, dbUser, dbPassword, dbName, dbPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Миграция
	if err := db.AutoMigrate(&models.Order{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// RabbitMQ Publisher
	rabbitURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/")
	mqPublisher, err := transport.NewRabbitMQPublisher(rabbitURL)
	if err != nil {
		log.Fatalf("Failed to create RabbitMQ publisher: %v", err)
	}
	defer mqPublisher.Close()

	// Сервисы
	repo := repository.NewOrderRepository(db)
	inventoryAddr := getEnv("INVENTORY_ADDR", "inventory-service:50051")
	orderService, err := service.NewOrderService(repo, inventoryAddr, mqPublisher)
	if err != nil {
		log.Fatalf("Failed to create order service: %v", err)
	}
	defer orderService.Close()

	// HTTP Server
	r := gin.Default()
	handler := transport.NewHTTPHandler(orderService)
	handler.RegisterRoutes(r)

	port := getEnv("PORT", "8080")
	log.Printf("Order Service starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
