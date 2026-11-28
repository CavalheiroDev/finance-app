package di

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestHealthAfterRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "data", "finance.sqlite3")

	initial, err := NewAPI(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer initial.Close()

	if _, err := initial.db.ExecContext(ctx, "INSERT INTO organizations (name) VALUES (?)", "Família de teste"); err != nil {
		t.Fatal(err)
	}
	if err := initial.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewAPI(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	var journalMode string
	if err := reopened.db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatal(err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal mode = %q, want wal", journalMode)
	}
	var foreignKeys int
	if err := reopened.db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatal(err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign keys = %d, want 1", foreignKeys)
	}

	var migrations int
	if err := reopened.db.QueryRowContext(ctx, "SELECT count(*) FROM schema_migrations").Scan(&migrations); err != nil {
		t.Fatal(err)
	}
	if migrations != 1 {
		t.Fatalf("applied migrations = %d, want 1", migrations)
	}
	var name string
	if err := reopened.db.QueryRowContext(ctx, "SELECT name FROM organizations").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Família de teste" {
		t.Fatalf("organization name = %q", name)
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	reopened.Handler.ServeHTTP(response, req)
	if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthy response = %d %s", response.Code, response.Body)
	}

	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	response = httptest.NewRecorder()
	reopened.Handler.ServeHTTP(response, req)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable response = %d %s", response.Code, response.Body)
	}
}
