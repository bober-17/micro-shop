package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"micro-shop/order-service/internal/models"
	"micro-shop/order-service/internal/repository"

	pb "micro-shop/order-service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type OrderService struct {
	repo          *repository.OrderRepository
	inventoryConn *grpc.ClientConn
	mqPublisher   MQPublisher
}

type MQPublisher interface {
	PublishOrderCreated(orderID uint, productID int64, quantity int32) error
}

func NewOrderService(repo *repository.OrderRepository, inventoryAddr string, mqPub MQPublisher) (*OrderService, error) {
	conn, err := grpc.Dial(inventoryAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to inventory service: %w", err)
	}

	return &OrderService{
		repo:          repo,
		inventoryConn: conn,
		mqPublisher:   mqPub,
	}, nil
}

func (s *OrderService) CreateOrder(req *models.CreateOrderRequest) (*models.Order, error) {
	// 1. Проверяем наличие через gRPC
	client := pb.NewInventoryServiceClient(s.inventoryConn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.CheckAvailability(ctx, &pb.CheckAvailabilityRequest{
		ProductId: req.ProductID,
		Quantity:  req.Quantity,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to check availability: %w", err)
	}

	if !resp.Available {
		return nil, fmt.Errorf("product not available: %s", resp.Message)
	}

	// 2. Создаем заказ
	order := &models.Order{
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
		Status:    "pending",
	}

	if err := s.repo.Create(order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// 3. Публикуем событие в RabbitMQ для резервирования
	if err := s.mqPublisher.PublishOrderCreated(order.ID, order.ProductID, order.Quantity); err != nil {
		log.Printf("Failed to publish order created event: %v", err)
		// Не возвращаем ошибку, так как заказ уже создан
	}

	return order, nil
}

func (s *OrderService) GetOrder(id uint) (*models.Order, error) {
	return s.repo.GetByID(id)
}

func (s *OrderService) GetAllOrders() ([]models.Order, error) {
	return s.repo.GetAll()
}

func (s *OrderService) Close() {
	if s.inventoryConn != nil {
		s.inventoryConn.Close()
	}
}
