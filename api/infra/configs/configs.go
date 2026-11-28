package configs

import "github.com/caarlos0/env/v11"

type Config struct {
	HTTPAddr     string `env:"FINANCE_HTTP_ADDR" envDefault:"127.0.0.1:8080"`
	DatabasePath string `env:"FINANCE_DB_PATH" envDefault:"data/finance.sqlite3"`
}

func Load() (Config, error) {
	return env.ParseAs[Config]()
}
