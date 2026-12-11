package graph

import (
	"context"

	"github.com/mini4141/go-federated-graph-search/services/pricing/graph/model"
)

// Prices reads prices from the database.
type Prices interface {
	Price(ctx context.Context, id string) (float64, string, error)
}

// Availability asks the inventory service over gRPC whether a product is in stock.
type Availability interface {
	InStock(ctx context.Context, id string) (bool, error)
}

type Resolver struct {
	Prices Prices
	Stock  Availability
}

func (r *entityResolver) FindProductByID(ctx context.Context, id string) (*model.Product, error) {
	amount, currency, err := r.Prices.Price(ctx, id)
	if err != nil {
		return nil, err
	}
	ok, err := r.Stock.InStock(ctx, id)
	if err != nil {
		return nil, err
	}
	return &model.Product{ID: id, Price: &model.Money{Amount: amount, Currency: currency}, Available: ok}, nil
}

func (r *queryResolver) Price(ctx context.Context, productID string) (*model.Money, error) {
	amount, currency, err := r.Prices.Price(ctx, productID)
	if err != nil {
		return nil, err
	}
	return &model.Money{Amount: amount, Currency: currency}, nil
}

func (r *Resolver) Entity() EntityResolver { return &entityResolver{r} }

func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type (
	entityResolver struct{ *Resolver }
	queryResolver  struct{ *Resolver }
)
