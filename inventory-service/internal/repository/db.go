package repository

import (
	"micro-shop/inventory-service/internal/models"

	"gorm.io/gorm"
)

type InventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) GetProduct(id int64) (*models.Product, error) {
	var product models.Product
	err := r.db.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *InventoryRepository) CheckAvailability(productID int64, quantity int32) (bool, error) {
	var product models.Product
	err := r.db.First(&product, productID).Error
	if err != nil {
		return false, err
	}
	return product.Quantity >= quantity, nil
}

func (r *InventoryRepository) ReserveProduct(productID int64, quantity int32) error {
	return r.db.Model(&models.Product{}).
		Where("id = ? AND quantity >= ?", productID, quantity).
		UpdateColumn("quantity", gorm.Expr("quantity - ?", quantity)).Error
}

func (r *InventoryRepository) GetAllProducts() ([]models.Product, error) {
	var products []models.Product
	err := r.db.Find(&products).Error
	return products, err
}

func (r *InventoryRepository) CreateProduct(product *models.Product) error {
	return r.db.Create(product).Error
}
