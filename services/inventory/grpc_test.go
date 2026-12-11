package main

import (
	"context"
	"testing"

	inventoryv1 "github.com/mini4141/go-federated-graph-search/gen/inventory/v1"
)

type fakeStore map[string]int

func (f fakeStore) Qty(_ context.Context, id string) (int, error) {
	q, ok := f[id]
	if !ok {
		return 0, ErrNotFound
	}
	return q, nil
}

func TestAvailability(t *testing.T) {
	s := &grpcServer{store: fakeStore{"p1": 3}}
	resp, err := s.Availability(context.Background(), &inventoryv1.AvailabilityRequest{ProductId: "p1"})
	if err != nil || !resp.InStock || resp.Qty != 3 {
		t.Fatalf("got %+v, %v", resp, err)
	}
}
