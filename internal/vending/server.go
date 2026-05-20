package vending

import (
	"context"

	vendingv1 "github.com/Norzuiso/protocol/gen/go/vending/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	vendingv1.UnimplementedVendingMachineServiceServer
	products map[int32]*vendingv1.Product
}

func NewServer() *Server {
	return &Server{
		products: map[int32]*vendingv1.Product{
			1: {Id: 1, Name: "A", PriceCents: 180, Stock: 10},
			2: {Id: 2, Name: "B", PriceCents: 170, Stock: 10},
			3: {Id: 3, Name: "C", PriceCents: 100, Stock: 10},
			4: {Id: 4, Name: "D", PriceCents: 150, Stock: 10},
		},
	}
}

func (s *Server) ListProducts(ctx context.Context, req *vendingv1.ListProductsRequest) (*vendingv1.ListProductsResponse, error) {
	response := &vendingv1.ListProductsResponse{}
	for _, product := range s.products {
		response.Items = append(response.Items, product)
	}
	return response, nil
}

func (s *Server) DispenseProduct(ctx context.Context, req *vendingv1.DispenseProductRequest) (*vendingv1.DispenseProductResponse, error) {
	item, ok := s.products[req.ProductId]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "Product %d does not exists", req.ProductId)
	}

	if item.Stock <= 0 {
		return nil, status.Errorf(codes.FailedPrecondition, "Product %d does not have stock", req.ProductId)
	}

	item.Stock--
	return &vendingv1.DispenseProductResponse{}, nil
}
