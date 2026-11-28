package configs

import "testing"

func TestLoad(t *testing.T) {
	t.Run("uses defaults for empty environment variables", func(t *testing.T) {
		t.Setenv("FINANCE_HTTP_ADDR", "")
		t.Setenv("FINANCE_DB_PATH", "")

		got, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		want := Config{HTTPAddr: "127.0.0.1:8080", DatabasePath: "data/finance.sqlite3"}
		if got != want {
			t.Errorf("Load() = %+v, want %+v", got, want)
		}
	})

	t.Run("uses values from the environment", func(t *testing.T) {
		t.Setenv("FINANCE_HTTP_ADDR", "127.0.0.1:9090")
		t.Setenv("FINANCE_DB_PATH", "data/test.sqlite3")

		got, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		want := Config{HTTPAddr: "127.0.0.1:9090", DatabasePath: "data/test.sqlite3"}
		if got != want {
			t.Errorf("Load() = %+v, want %+v", got, want)
		}
	})
}
