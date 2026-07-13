package grpc

import (
	"context"
	"time"

	"desafio_clean_architecture/internal/domain"
	"desafio_clean_architecture/internal/usecase"
	"desafio_clean_architecture/proto"
)

type OrderServiceServer struct {
	useCase *usecase.OrderUseCase
	proto.UnimplementedOrderServiceServer
}

func NewOrderServiceServer(useCase *usecase.OrderUseCase) *OrderServiceServer {
	return &OrderServiceServer{useCase: useCase}
}

func (s *OrderServiceServer) ListOrders(ctx context.Context, req *proto.ListOrdersRequest) (*proto.ListOrdersResponse, error) {
	orders, err := s.useCase.ListOrders(ctx)
	if err != nil {
		return nil, err
	}
	response := &proto.ListOrdersResponse{Orders: make([]*proto.Order, 0, len(orders))}
	for _, order := range orders {
		response.Orders = append(response.Orders, &proto.Order{
			Id:           order.ID,
			CustomerName: order.CustomerName,
			Total:        order.Total,
			CreatedAt:    order.CreatedAt.Format(time.RFC3339),
		})
	}
	return response, nil
}

func (s *OrderServiceServer) CreateOrder(ctx context.Context, req *proto.CreateOrderRequest) (*proto.OrderResponse, error) {
	order, err := s.useCase.CreateOrder(ctx, domain.Order{CustomerName: req.CustomerName, Total: req.Total})
	if err != nil {
		return nil, err
	}
	return &proto.OrderResponse{Order: &proto.Order{
		Id:           order.ID,
		CustomerName: order.CustomerName,
		Total:        order.Total,
		CreatedAt:    order.CreatedAt.Format(time.RFC3339),
	}}, nil
}
