package graph

import (
	"context"
	"testing"

	"github.com/mini4141/go-federated-graph-search/services/catalogue/graph/model"
)

type fakeProducts struct{ gotLimit int }

func (f *fakeProducts) Get(_ context.Context, id string) (*model.Product, error) {
	return &model.Product{ID: id, Name: "Compact Sofa"}, nil
}

func (f *fakeProducts) Search(_ context.Context, _ string, limit int) ([]*model.Product, error) {
	f.gotLimit = limit
	return []*model.Product{{ID: "p1"}}, nil
}

func TestSearchDefaultsToTen(t *testing.T) {
	f := &fakeProducts{}
	r := &Resolver{Products: f}
	out, err := r.Query().Search(context.Background(), "couch", nil)
	if err != nil || len(out) != 1 || f.gotLimit != 10 {
		t.Fatalf("got %v, limit %d, %v", out, f.gotLimit, err)
	}
}
