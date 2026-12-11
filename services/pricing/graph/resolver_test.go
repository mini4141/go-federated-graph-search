package graph

import (
	"context"
	"testing"
)

type fakePrices struct{}

func (fakePrices) Price(context.Context, string) (float64, string, error) { return 19.99, "USD", nil }

type fakeStock struct{}

func (fakeStock) InStock(context.Context, string) (bool, error) { return true, nil }

func TestEntityReturnsPriceAndAvailability(t *testing.T) {
	r := &Resolver{Prices: fakePrices{}, Stock: fakeStock{}}
	p, err := r.Entity().FindProductByID(context.Background(), "p1")
	if err != nil || p.Price.Amount != 19.99 || !p.Available {
		t.Fatalf("got %+v, %v", p, err)
	}
}
