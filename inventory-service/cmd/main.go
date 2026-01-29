package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"micro-shop/inventory-service/internal/models"
	"micro-shop/inventory-service/internal/repository"
	"micro-shop/inventory-service/internal/service"
	"micro-shop/inventory-service/internal/transport"
	pb "micro-shop/inventory-service/proto"

	"google.golang.org/grpc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	time.Sleep(5 * time.Second)

	dbHost := getEnv("DB_HOST", "inventory-db")
	dbUser := getEnv("DB_USER", "inventoryuser")
	dbPassword := getEnv("DB_PASSWORD", "inventorypass")
	dbName := getEnv("DB_NAME", "inventorydb")
	dbPort := getEnv("DB_PORT", "5432")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		dbHost, dbUser, dbPassword, dbName, dbPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(&models.Product{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	seedProducts(db)

	repo := repository.NewInventoryRepository(db)
	inventoryService := service.NewInventoryService(repo)

	grpcPort := getEnv("GRPC_PORT", "50051")
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterInventoryServiceServer(grpcServer, transport.NewGRPCServer(inventoryService))

	go func() {
		log.Printf("gRPC server starting on port %s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	rabbitURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/")
	mqConsumer, err := transport.NewRabbitMQConsumer(rabbitURL, inventoryService)
	if err != nil {
		log.Fatalf("Failed to create RabbitMQ consumer: %v", err)
	}
	defer mqConsumer.Close()

	if err := mqConsumer.Start(); err != nil {
		log.Fatalf("Failed to start RabbitMQ consumer: %v", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	grpcServer.GracefulStop()
}

func seedProducts(db *gorm.DB) {
	var count int64
	db.Model(&models.Product{}).Count(&count)
	if count > 0 {
		return
	}

	products := []models.Product{
		{ID: 1, Name: "Laptop", Quantity: 10},
		{ID: 2, Name: "Mouse", Quantity: 50},
		{ID: 3, Name: "Keyboard", Quantity: 30},
	}

	for _, p := range products {
		db.Create(&p)
	}
	log.Println("Seeded initial products")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
