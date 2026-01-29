package models

import "time"

type Order struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ProductID int64     `json:"product_id" gorm:"not null"`
	Quantity  int32     `json:"quantity" gorm:"not null"`
	Status    string    `json:"status" gorm:"default:'pending'"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateOrderRequest struct {
	ProductID int64 `json:"product_id" binding:"required"`
	Quantity  int32 `json:"quantity" binding:"required,min=1"`
}
