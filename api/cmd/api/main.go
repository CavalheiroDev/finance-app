package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CavalheiroDev/finance-app/api/internal/database"
	"github.com/CavalheiroDev/finance-app/api/internal/httpapi"
	"github.com/CavalheiroDev/finance-app/api/internal/repository"
	"github.com/CavalheiroDev/finance-app/api/internal/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	startupCtx, cancelStartup := context.WithTimeout(ctx, 15*time.Second)
	defer cancelStartup()

	db, err := database.Open(startupCtx, envOrDefault("FINANCE_DB_PATH", "data/finance.sqlite3"))
	if err != nil {
		return err
	}
	defer db.Close()

	server := &http.Server{
		Addr:              envOrDefault("FINANCE_HTTP_ADDR", "127.0.0.1:8080"),
		Handler:           httpapi.New(service.NewHealth(repository.NewHealth(db))),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverResult := make(chan error, 1)
	go func() {
		log.Printf("Starting API on %s", server.Addr)
		serverResult <- server.ListenAndServe()
	}()

	select {
	case err := <-serverResult:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()
		return server.Shutdown(shutdownCtx)
	}
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
