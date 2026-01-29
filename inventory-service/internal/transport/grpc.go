package transport

import (
	"context"

	"micro-shop/inventory-service/internal/service"
	pb "micro-shop/inventory-service/proto"
)

type GRPCServer struct {
	pb.UnimplementedInventoryServiceServer
	service *service.InventoryService
}

func NewGRPCServer(service *service.InventoryService) *GRPCServer {
	return &GRPCServer{service: service}
}

func (s *GRPCServer) CheckAvailability(ctx context.Context, req *pb.CheckAvailabilityRequest) (*pb.CheckAvailabilityResponse, error) {
	available, message, err := s.service.CheckAvailability(req.ProductId, req.Quantity)
	if err != nil {
		return &pb.CheckAvailabilityResponse{
			Available: false,
			Message:   err.Error(),
		}, nil
	}

	return &pb.CheckAvailabilityResponse{
		Available: available,
		Message:   message,
	}, nil
}
