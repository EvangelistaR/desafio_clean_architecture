package postgres

import (
	"context"
	"database/sql"
	"time"

	"desafio_clean_architecture/internal/domain"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, order domain.Order) (domain.Order, error) {
	query := `INSERT INTO orders (customer_name, total) VALUES ($1, $2) RETURNING id, created_at`
	var createdAt time.Time
	var id int64
	if err := r.db.QueryRowContext(ctx, query, order.CustomerName, order.Total).Scan(&id, &createdAt); err != nil {
		return domain.Order{}, err
	}
	order.ID = id
	order.CreatedAt = createdAt
	return order, nil
}

func (r *OrderRepository) List(ctx context.Context) ([]domain.Order, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, customer_name, total, created_at FROM orders ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]domain.Order, 0)
	for rows.Next() {
		var order domain.Order
		if err := rows.Scan(&order.ID, &order.CustomerName, &order.Total, &order.CreatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}
