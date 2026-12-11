//go:build integration

package main

import (
	"context"
	"testing"

	"github.com/mini4141/go-federated-graph-search/internal/platform"
)

func TestPriceFromPostgres(t *testing.T) {
	ctx := context.Background()
	store := NewPGStore(platform.TestPostgres(t))
	if err := store.Migrate(ctx, 500); err != nil {
		t.Fatal(err)
	}
	amount, currency, err := store.Price(ctx, "p0001")
	if err != nil || amount != 21.36 || currency != "USD" {
		t.Fatalf("got %v %s, %v", amount, currency, err)
	}
}
