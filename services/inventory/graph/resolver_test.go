package graph

import (
	"context"
	"testing"
)

type fakeStock map[string]int

func (f fakeStock) Qty(_ context.Context, id string) (int, error) { return f[id], nil }

func TestEntityReturnsStock(t *testing.T) {
	r := &Resolver{Store: fakeStock{"p1": 7}}
	p, err := r.Entity().FindProductByID(context.Background(), "p1")
	if err != nil || p.Stock != 7 {
		t.Fatalf("got %+v, %v", p, err)
	}
}
