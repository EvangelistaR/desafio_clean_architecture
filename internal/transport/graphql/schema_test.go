package graphql

import (
	"context"
	"testing"

	graphqlgo "github.com/graphql-go/graphql"

	"desafio_clean_architecture/internal/domain"
	"desafio_clean_architecture/internal/usecase"
)

type repositoryStub struct{ orders []domain.Order }

func (r repositoryStub) Create(context.Context, domain.Order) (domain.Order, error) {
	return domain.Order{}, nil
}
func (r repositoryStub) List(context.Context) ([]domain.Order, error) { return r.orders, nil }

func TestListOrders(t *testing.T) {
	schema := NewSchema(usecase.NewOrderUseCase(repositoryStub{orders: []domain.Order{{ID: 1, CustomerName: "Alice", Total: 123.45}}}))
	result := graphqlgo.Do(graphqlgo.Params{Schema: schema, RequestString: `{ ListOrders { id customer_name total } }`})

	if len(result.Errors) != 0 {
		t.Fatalf("query returned errors: %v", result.Errors)
	}
	orders := result.Data.(map[string]interface{})["ListOrders"].([]interface{})
	if len(orders) != 1 {
		t.Fatalf("orders = %#v, want one order", orders)
	}
}
