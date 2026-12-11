//go:build integration

package main

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	inventoryv1 "github.com/mini4141/go-federated-graph-search/gen/inventory/v1"
	"github.com/mini4141/go-federated-graph-search/internal/platform"
)

// One happy path: PostgreSQL seeding, then the stock answered over gRPC.
func TestStockOverGRPC(t *testing.T) {
	ctx := context.Background()
	store := NewPGStore(platform.TestPostgres(t))
	if err := store.Migrate(ctx, 500); err != nil {
		t.Fatal(err)
	}
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	gs := grpc.NewServer()
	inventoryv1.RegisterInventoryServiceServer(gs, &grpcServer{store: store})
	go func() { _ = gs.Serve(lis) }()
	defer gs.Stop()

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	resp, err := inventoryv1.NewInventoryServiceClient(conn).Availability(ctx, &inventoryv1.AvailabilityRequest{ProductId: "p0001"})
	if err != nil || resp.Qty != 7 || !resp.InStock {
		t.Fatalf("got %+v, %v", resp, err)
	}
}
