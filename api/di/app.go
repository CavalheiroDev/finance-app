package di

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	healthapp "github.com/CavalheiroDev/finance-app/api/application/health"
	"github.com/CavalheiroDev/finance-app/api/infra/configs"
	healthinfra "github.com/CavalheiroDev/finance-app/api/infra/health"
	"github.com/CavalheiroDev/finance-app/api/infra/sqlite"
	"github.com/CavalheiroDev/finance-app/api/transport"
	healthhttp "github.com/CavalheiroDev/finance-app/api/transport/health"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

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
	return fx.New(fx.Provide(configs.Load), apiModule)
}

func openDatabase(lifecycle fx.Lifecycle, cfg configs.Config) (*sql.DB, error) {
	db, err := sqlite.Open(cfg.DatabasePath)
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

func registerHTTPServer(lifecycle fx.Lifecycle, shutdowner fx.Shutdowner, cfg configs.Config, router *gin.Engine) {
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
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
