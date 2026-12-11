package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mini4141/go-federated-graph-search/internal/platform"
)

const schema = `CREATE TABLE IF NOT EXISTS price (
  product_id TEXT PRIMARY KEY,
  amount     NUMERIC(10,2) NOT NULL,
  currency   TEXT NOT NULL
)`

// ErrNotFound is returned when a product has no price row.
var ErrNotFound = errors.New("price not found")

// PGStore keeps prices in PostgreSQL.
type PGStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

// Migrate creates the table and loads n demo rows when it is empty.
func (s *PGStore) Migrate(ctx context.Context, n int) error {
	if _, err := s.pool.Exec(ctx, schema); err != nil {
		return err
	}
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM price`).Scan(&count); err != nil || count > 0 {
		return err
	}
	batch := &pgx.Batch{}
	for _, p := range platform.Catalog(n) {
		batch.Queue(`INSERT INTO price (product_id, amount, currency) VALUES ($1, $2, 'USD') ON CONFLICT DO NOTHING`,
			p.ID, float64(p.PriceCents)/100)
	}
	return s.pool.SendBatch(ctx, batch).Close()
}

// Price returns the amount and currency of a product.
func (s *PGStore) Price(ctx context.Context, id string) (float64, string, error) {
	var amount float64
	var currency string
	err := s.pool.QueryRow(ctx, `SELECT amount::float8, currency FROM price WHERE product_id = $1`, id).Scan(&amount, &currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", ErrNotFound
	}
	return amount, currency, err
}
