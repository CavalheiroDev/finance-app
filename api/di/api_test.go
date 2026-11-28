package di

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CavalheiroDev/finance-app/api/infra/configs"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

func TestHealthAfterRestart(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "data", "finance.sqlite3")

	var initialDB *sql.DB
	initial := fx.New(
		apiModule,
		fx.Supply(configs.Config{HTTPAddr: "127.0.0.1:0", DatabasePath: path}),
		fx.Populate(&initialDB),
		fx.NopLogger,
	)
	if err := initial.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { initial.Stop(context.Background()) })

	if _, err := initialDB.ExecContext(ctx, "INSERT INTO organizations (name) VALUES (?)", "Família de teste"); err != nil {
		t.Fatal(err)
	}
	if err := initial.Stop(ctx); err != nil {
		t.Fatal(err)
	}

	var reopenedDB *sql.DB
	var router *gin.Engine
	reopened := fx.New(
		apiModule,
		fx.Supply(configs.Config{HTTPAddr: "127.0.0.1:0", DatabasePath: path}),
		fx.Populate(&reopenedDB, &router),
		fx.NopLogger,
	)
	if err := reopened.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reopened.Stop(context.Background()) })

	var journalMode string
	if err := reopenedDB.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatal(err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal mode = %q, want wal", journalMode)
	}
	var foreignKeys int
	if err := reopenedDB.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatal(err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign keys = %d, want 1", foreignKeys)
	}

	var migrations int
	if err := reopenedDB.QueryRowContext(ctx, "SELECT count(*) FROM schema_migrations").Scan(&migrations); err != nil {
		t.Fatal(err)
	}
	if migrations != 1 {
		t.Fatalf("applied migrations = %d, want 1", migrations)
	}
	var name string
	if err := reopenedDB.QueryRowContext(ctx, "SELECT name FROM organizations").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Família de teste" {
		t.Fatalf("organization name = %q", name)
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthy response = %d %s", response.Code, response.Body)
	}

	if err := reopened.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable response = %d %s", response.Code, response.Body)
	}
}

func TestStartupClosesDatabaseWhenHTTPAddressIsInUse(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var db *sql.DB
	app := fx.New(apiModule, fx.Supply(configs.Config{
		HTTPAddr:     listener.Addr().String(),
		DatabasePath: filepath.Join(t.TempDir(), "finance.sqlite3"),
	}), fx.Populate(&db), fx.NopLogger)

	if err := app.Err(); err != nil {
		t.Fatal(err)
	}
	startErr := app.Start(ctx)
	if startErr == nil {
		app.Stop(ctx)
		t.Fatal("startup succeeded on an occupied address")
	}
	var listenErr *net.OpError
	if !errors.As(startErr, &listenErr) || listenErr.Op != "listen" {
		t.Fatalf("expected a listen error, got %v", startErr)
	}
	if err := db.PingContext(ctx); err == nil {
		t.Fatal("database remained open after failed startup")
	}
}
