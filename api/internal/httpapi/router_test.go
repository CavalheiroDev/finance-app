package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CavalheiroDev/finance-app/api/internal/database"
	"github.com/CavalheiroDev/finance-app/api/internal/repository"
	"github.com/CavalheiroDev/finance-app/api/internal/service"
)

func TestHealthAfterRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "data", "finance.sqlite3")

	db, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := db.ExecContext(ctx, "INSERT INTO organizations (name) VALUES (?)", "Família de teste"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	var journalMode string
	if err := reopened.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatal(err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal mode = %q, want wal", journalMode)
	}
	var foreignKeys int
	if err := reopened.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatal(err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign keys = %d, want 1", foreignKeys)
	}

	var migrations int
	if err := reopened.QueryRowContext(ctx, "SELECT count(*) FROM schema_migrations").Scan(&migrations); err != nil {
		t.Fatal(err)
	}
	if migrations != 1 {
		t.Fatalf("applied migrations = %d, want 1", migrations)
	}
	var name string
	if err := reopened.QueryRowContext(ctx, "SELECT name FROM organizations").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Família de teste" {
		t.Fatalf("organization name = %q", name)
	}

	router := New(service.NewHealth(repository.NewHealth(reopened)))
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthy response = %d %s", response.Code, response.Body)
	}

	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable response = %d %s", response.Code, response.Body)
	}
}
