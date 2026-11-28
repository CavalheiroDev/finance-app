package di

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/CavalheiroDev/finance-app/api/internal/httpapi"
	"github.com/CavalheiroDev/finance-app/api/internal/infra/sqlite"
	"github.com/CavalheiroDev/finance-app/api/internal/service"
)

type API struct {
	Handler http.Handler
	db      *sql.DB
}

func NewAPI(ctx context.Context, databasePath string) (*API, error) {
	db, err := sqlite.Open(ctx, databasePath)
	if err != nil {
		return nil, err
	}

	healthRepository := sqlite.NewHealthRepository(db)
	healthService := service.NewHealth(healthRepository)

	return &API{Handler: httpapi.New(healthService), db: db}, nil
}

func (a *API) Close() error {
	return a.db.Close()
}
