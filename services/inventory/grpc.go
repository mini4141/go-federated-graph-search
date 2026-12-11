package main

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	inventoryv1 "github.com/mini4141/go-federated-graph-search/gen/inventory/v1"
)

type qtyReader interface {
	Qty(ctx context.Context, id string) (int, error)
}

// grpcServer implements inventory.v1.InventoryService.
type grpcServer struct {
	inventoryv1.UnimplementedInventoryServiceServer
	store qtyReader
}

func (s *grpcServer) Availability(ctx context.Context, req *inventoryv1.AvailabilityRequest) (*inventoryv1.AvailabilityResponse, error) {
	qty, err := s.store.Qty(ctx, req.GetProductId())
	if errors.Is(err, ErrNotFound) {
		return nil, status.Error(codes.NotFound, "product not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &inventoryv1.AvailabilityResponse{ProductId: req.GetProductId(), Qty: int32(qty), InStock: qty > 0}, nil
}
