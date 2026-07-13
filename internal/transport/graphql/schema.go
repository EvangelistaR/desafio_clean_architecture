package graphql

import (
	"github.com/graphql-go/graphql"

	"desafio_clean_architecture/internal/usecase"
)

func NewSchema(useCase *usecase.OrderUseCase) graphql.Schema {
	orderType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Order",
		Fields: graphql.Fields{
			"id":            &graphql.Field{Type: graphql.Int},
			"customer_name": &graphql.Field{Type: graphql.String},
			"total":         &graphql.Field{Type: graphql.Float},
			"created_at":    &graphql.Field{Type: graphql.String},
		},
	})

	rootQuery := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"ListOrders": &graphql.Field{
				Type: graphql.NewList(orderType),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					return useCase.ListOrders(p.Context)
				},
			},
		},
	})

	schema, _ := graphql.NewSchema(graphql.SchemaConfig{
		Query: rootQuery,
	})
	return schema
}
