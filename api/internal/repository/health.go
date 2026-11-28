package repository

import (
	"context"
	"database/sql"

	"github.com/CavalheiroDev/finance-app/api/internal/repository/sqlitequeries"
)

type Health struct {
	queries *sqlitequeries.Queries
}

func NewHealth(db *sql.DB) *Health {
	return &Health{queries: sqlitequeries.New(db)}
}

func (r *Health) Check(ctx context.Context) error {
	_, err := r.queries.CheckDatabase(ctx)
	return err
}
