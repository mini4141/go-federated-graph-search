package main

import (
	"context"

	"google.golang.org/grpc"

	inventoryv1 "github.com/mini4141/go-federated-graph-search/gen/inventory/v1"
)

// grpcAvailability calls inventory.v1.InventoryService.
type grpcAvailability struct{ client inventoryv1.InventoryServiceClient }

func newGRPCAvailability(conn grpc.ClientConnInterface) *grpcAvailability {
	return &grpcAvailability{client: inventoryv1.NewInventoryServiceClient(conn)}
}

func (a *grpcAvailability) InStock(ctx context.Context, id string) (bool, error) {
	resp, err := a.client.Availability(ctx, &inventoryv1.AvailabilityRequest{ProductId: id})
	if err != nil {
		return false, err
	}
	return resp.GetInStock(), nil
}
