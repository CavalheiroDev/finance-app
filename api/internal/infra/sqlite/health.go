package sqlite

import (
	"context"
	"database/sql"

	"github.com/CavalheiroDev/finance-app/api/internal/infra/sqlite/sqlitequeries"
)

type HealthRepository struct {
	queries *sqlitequeries.Queries
}

func NewHealthRepository(db *sql.DB) *HealthRepository {
	return &HealthRepository{queries: sqlitequeries.New(db)}
}

func (r *HealthRepository) Check(ctx context.Context) error {
	_, err := r.queries.CheckDatabase(ctx)
	return err
}
