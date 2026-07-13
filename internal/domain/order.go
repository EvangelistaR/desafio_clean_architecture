package domain

import (
	"context"
	"time"
)

type Order struct {
	ID           int64     `json:"id"`
	CustomerName string    `json:"customer_name"`
	Total        float64   `json:"total"`
	CreatedAt    time.Time `json:"created_at"`
}

type OrderRepository interface {
	Create(ctx context.Context, order Order) (Order, error)
	List(ctx context.Context) ([]Order, error)
}
