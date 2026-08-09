package repository

import (
	"context"
	"fmt"

	"github.com/truongntn/keyloop-document-viewer/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Postgres persists document search audit records.
type Postgres struct {
	Pool *pgxpool.Pool
}

// New opens a connection pool and applies schema migrations.
func New(ctx context.Context, databaseURL string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	repo := &Postgres{Pool: pool}
	if err := repo.Init(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return repo, nil
}

// Init creates the search history table if it does not exist.
func (r *Postgres) Init(ctx context.Context) error {
	_, err := r.Pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS document_searches (
			id BIGSERIAL PRIMARY KEY,
			vin TEXT NOT NULL,
			document_count INTEGER NOT NULL,
			sales_status TEXT NOT NULL DEFAULT '',
			service_status TEXT NOT NULL DEFAULT '',
			searched_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS document_searches_vin_idx ON document_searches (vin);
		CREATE INDEX IF NOT EXISTS document_searches_searched_at_idx ON document_searches (searched_at DESC);
	`)
	if err != nil {
		return fmt.Errorf("init schema: %w", err)
	}
	return nil
}

// SaveSearch stores audit metadata for a VIN aggregation request.
func (r *Postgres) SaveSearch(ctx context.Context, record domain.SearchRecord) error {
	_, err := r.Pool.Exec(ctx,
		`INSERT INTO document_searches (vin, document_count, sales_status, service_status)
		 VALUES ($1, $2, $3, $4)`,
		record.VIN, record.DocumentCount, record.SalesStatus, record.ServiceStatus,
	)
	if err != nil {
		return fmt.Errorf("save search: %w", err)
	}
	return nil
}

// Ping verifies database connectivity for health checks.
func (r *Postgres) Ping(ctx context.Context) error {
	return r.Pool.Ping(ctx)
}

// Close releases the connection pool.
func (r *Postgres) Close() {
	r.Pool.Close()
}
