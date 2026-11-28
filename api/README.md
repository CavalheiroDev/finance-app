# API do app de finanças

A API usa Go, Gin e SQLite. O módulo requer Go 1.27 ou superior e um compilador C com CGO habilitado. O driver inclui o código do SQLite.

Com o GVM instalado, use o Go 1.27.4 no ambiente local.

```sh
gvm install go1.27.4 -B
gvm use go1.27.4 --default
go version
```

## Executar localmente

Na pasta `api`, resolva as dependências, execute os testes e inicie a API.

```sh
go mod tidy
go test ./...
go run ./cmd/api
```

Em outro terminal, consulte a saúde da API.

```sh
curl --fail http://127.0.0.1:8080/health
```

O endpoint responde com HTTP 200 e `{"status":"ok"}` enquanto o banco estiver acessível. A API responde com HTTP 503 se a conexão com o banco falhar.

| Variável | Valor padrão | Uso |
| --- | --- | --- |
| `FINANCE_HTTP_ADDR` | `127.0.0.1:8080` | Endereço de escuta |
| `FINANCE_DB_PATH` | `data/finance.sqlite3` | Caminho do arquivo SQLite, relativo ao diretório de execução |

Na inicialização, a API aplica os arquivos SQL em ordem pelo prefixo numérico e registra cada versão no SQLite. Para adicionar uma migração, crie o próximo arquivo em [migrations](internal/database/migrations/).
