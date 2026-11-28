package di

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	healthapp "github.com/CavalheiroDev/finance-app/api/application/health"
	healthinfra "github.com/CavalheiroDev/finance-app/api/infra/health"
	"github.com/CavalheiroDev/finance-app/api/infra/sqlite"
	"github.com/CavalheiroDev/finance-app/api/transport"
	healthhttp "github.com/CavalheiroDev/finance-app/api/transport/health"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

type config struct {
	httpAddr     string
	databasePath string
}

var apiModule = fx.Options(
	fx.StartTimeout(15*time.Second),
	fx.StopTimeout(5*time.Second),
	fx.Provide(
		openDatabase,
		fx.Annotate(healthinfra.NewHealthRepository, fx.As(new(healthapp.HealthRepository))),
		healthapp.NewCheckHealthService,
		healthhttp.NewCheckHealthController,
		transport.NewRouter,
	),
	fx.Invoke(registerHTTPServer),
)

func NewApp() *fx.App {
	return fx.New(fx.Provide(loadConfig), apiModule)
}

func loadConfig() config {
	return config{
		httpAddr:     envOrDefault("FINANCE_HTTP_ADDR", "127.0.0.1:8080"),
		databasePath: envOrDefault("FINANCE_DB_PATH", "data/finance.sqlite3"),
	}
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func openDatabase(lifecycle fx.Lifecycle, cfg config) (*sql.DB, error) {
	db, err := sqlite.Open(cfg.databasePath)
	if err != nil {
		return nil, err
	}

	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := sqlite.Migrate(ctx, db); err != nil {
				return errors.Join(fmt.Errorf("migrate SQLite: %w", err), db.Close())
			}
			return nil
		},
		OnStop: func(context.Context) error { return db.Close() },
	})
	return db, nil
}

func registerHTTPServer(lifecycle fx.Lifecycle, shutdowner fx.Shutdowner, cfg config, router *gin.Engine) {
	server := &http.Server{
		Addr:              cfg.httpAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			var listenConfig net.ListenConfig
			listener, err := listenConfig.Listen(ctx, "tcp", server.Addr)
			if err != nil {
				return err
			}

			log.Printf("Starting API on %s", listener.Addr())
			go func() {
				if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Printf("HTTP server stopped: %v", err)
					if err := shutdowner.Shutdown(fx.ExitCode(1)); err != nil {
						log.Printf("Cannot shut down API: %v", err)
					}
				}
			}()
			return nil
		},
		OnStop: server.Shutdown,
	})
}
