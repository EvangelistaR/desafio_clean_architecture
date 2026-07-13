package grpc

import (
	"context"
	"testing"
	"time"

	"desafio_clean_architecture/internal/domain"
	"desafio_clean_architecture/internal/usecase"
	"desafio_clean_architecture/proto"
)

type repositoryStub struct{ orders []domain.Order }

func (r repositoryStub) Create(context.Context, domain.Order) (domain.Order, error) {
	return domain.Order{}, nil
}
func (r repositoryStub) List(context.Context) ([]domain.Order, error) { return r.orders, nil }

func TestListOrders(t *testing.T) {
	service := NewOrderServiceServer(usecase.NewOrderUseCase(repositoryStub{orders: []domain.Order{{
		ID: 7, CustomerName: "Alice", Total: 123.45, CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}}}))

	response, err := service.ListOrders(context.Background(), &proto.ListOrdersRequest{})
	if err != nil {
		t.Fatalf("ListOrders returned an error: %v", err)
	}
	if len(response.Orders) != 1 || response.Orders[0].GetCustomerName() != "Alice" || response.Orders[0].GetCreatedAt() != "2026-01-02T03:04:05Z" {
		t.Fatalf("unexpected response: %#v", response)
	}
}
