package graph

import (
	"context"

	"github.com/mini4141/go-federated-graph-search/services/catalogue/graph/model"
)

// Products is the search backend the subgraph needs.
type Products interface {
	Get(ctx context.Context, id string) (*model.Product, error)
	Search(ctx context.Context, q string, limit int) ([]*model.Product, error)
}

type Resolver struct{ Products Products }

func (r *entityResolver) FindProductByID(ctx context.Context, id string) (*model.Product, error) {
	return r.Products.Get(ctx, id)
}

func (r *queryResolver) Product(ctx context.Context, id string) (*model.Product, error) {
	return r.Products.Get(ctx, id)
}

func (r *queryResolver) Search(ctx context.Context, q string, limit *int) ([]*model.Product, error) {
	n := 10
	if limit != nil {
		n = *limit
	}
	return r.Products.Search(ctx, q, n)
}

func (r *Resolver) Entity() EntityResolver { return &entityResolver{r} }

func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type (
	entityResolver struct{ *Resolver }
	queryResolver  struct{ *Resolver }
)
