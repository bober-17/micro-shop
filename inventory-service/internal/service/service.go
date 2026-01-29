package service

import (
	"fmt"

	"micro-shop/inventory-service/internal/repository"
)

type InventoryService struct {
	repo *repository.InventoryRepository
}

func NewInventoryService(repo *repository.InventoryRepository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) CheckAvailability(productID int64, quantity int32) (bool, string, error) {
	available, err := s.repo.CheckAvailability(productID, quantity)
	if err != nil {
		return false, "Product not found", err
	}

	if !available {
		return false, "Insufficient quantity", nil
	}

	return true, "Product available", nil
}

func (s *InventoryService) ReserveProduct(productID int64, quantity int32) error {
	err := s.repo.ReserveProduct(productID, quantity)
	if err != nil {
		return fmt.Errorf("failed to reserve product: %w", err)
	}
	return nil
}
