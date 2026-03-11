package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

func (r *CreateProductRequest) Validate() error {
	if r.Name == "" {
		return ErrNameRequired
	}
	if r.Price < 0 {
		return ErrInvalidPrice
	}
	return nil
}

type ProductList struct {
	Products []Product `json:"products"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
}

type ProductEvent struct {
	Event       string    `json:"event"`
	ProductID   string    `json:"product_id"`
	ProductName string    `json:"product_name"`
	Timestamp   time.Time `json:"timestamp"`
}

// Domain errors.
var (
	ErrNameRequired = errors.New("product name is required")
	ErrInvalidPrice = errors.New("product price must be non-negative")
	ErrNotFound     = errors.New("product not found")
)
