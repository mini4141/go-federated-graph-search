package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mini4141/go-federated-graph-search/internal/platform"
)

const schema = `CREATE TABLE IF NOT EXISTS stock (
  product_id TEXT PRIMARY KEY,
  qty        INTEGER NOT NULL
)`

// PGStore keeps stock levels in PostgreSQL.
type PGStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

// Migrate creates the table and loads n demo rows when it is empty.
func (s *PGStore) Migrate(ctx context.Context, n int) error {
	if _, err := s.pool.Exec(ctx, schema); err != nil {
		return err
	}
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM stock`).Scan(&count); err != nil || count > 0 {
		return err
	}
	batch := &pgx.Batch{}
	for _, p := range platform.Catalog(n) {
		batch.Queue(`INSERT INTO stock (product_id, qty) VALUES ($1, $2) ON CONFLICT DO NOTHING`, p.ID, p.Qty)
	}
	return s.pool.SendBatch(ctx, batch).Close()
}

// Qty returns the stock of a product. Unknown products have no row.
func (s *PGStore) Qty(ctx context.Context, id string) (int, error) {
	var qty int
	err := s.pool.QueryRow(ctx, `SELECT qty FROM stock WHERE product_id = $1`, id).Scan(&qty)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return qty, err
}
