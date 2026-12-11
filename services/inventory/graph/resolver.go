package graph

import (
	"context"

	"github.com/mini4141/go-federated-graph-search/services/inventory/graph/model"
)

// StockReader is the data the subgraph needs.
type StockReader interface {
	Qty(ctx context.Context, id string) (int, error)
}

type Resolver struct{ Store StockReader }

func (r *entityResolver) FindProductByID(ctx context.Context, id string) (*model.Product, error) {
	qty, err := r.Store.Qty(ctx, id)
	if err != nil {
		return nil, err
	}
	return &model.Product{ID: id, Stock: qty}, nil
}

func (r *queryResolver) Stock(ctx context.Context, productID string) (*int, error) {
	qty, err := r.Store.Qty(ctx, productID)
	if err != nil {
		return nil, err
	}
	return &qty, nil
}

func (r *Resolver) Entity() EntityResolver { return &entityResolver{r} }

func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type (
	entityResolver struct{ *Resolver }
	queryResolver  struct{ *Resolver }
)
