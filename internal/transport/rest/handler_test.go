package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"desafio_clean_architecture/internal/domain"
	"desafio_clean_architecture/internal/usecase"
)

type repositoryStub struct{ orders []domain.Order }

func (r repositoryStub) Create(context.Context, domain.Order) (domain.Order, error) {
	return domain.Order{}, nil
}
func (r repositoryStub) List(context.Context) ([]domain.Order, error) { return r.orders, nil }

func TestListOrders(t *testing.T) {
	orders := []domain.Order{{ID: 1, CustomerName: "Alice", Total: 123.45, CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}}
	handler := NewOrderHandler(usecase.NewOrderUseCase(repositoryStub{orders: orders}))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/order", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got, want := recorder.Body.String(), `[{"id":1,"customer_name":"Alice","total":123.45,"created_at":"2026-01-02T03:04:05Z"}]`+"\n"; got != want {
		t.Fatalf("body = %s, want %s", got, want)
	}
}
