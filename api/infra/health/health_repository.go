package health

import (
	"context"
	"database/sql"

	"github.com/CavalheiroDev/finance-app/api/infra/health/db"
)

type HealthRepository struct {
	queries *db.Queries
}

func NewHealthRepository(conn *sql.DB) *HealthRepository {
	return &HealthRepository{queries: db.New(conn)}
}

func (r *HealthRepository) Check(ctx context.Context) error {
	_, err := r.queries.CheckDatabase(ctx)
	return err
}
