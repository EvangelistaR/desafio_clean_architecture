package usecase

import (
	"context"

	"desafio_clean_architecture/internal/domain"
)

type OrderUseCase struct {
	repository domain.OrderRepository
}

func NewOrderUseCase(repository domain.OrderRepository) *OrderUseCase {
	return &OrderUseCase{repository: repository}
}

func (uc *OrderUseCase) ListOrders(ctx context.Context) ([]domain.Order, error) {
	return uc.repository.List(ctx)
}

func (uc *OrderUseCase) CreateOrder(ctx context.Context, order domain.Order) (domain.Order, error) {
	return uc.repository.Create(ctx, order)
}
