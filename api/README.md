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

Na inicialização, a API aplica os arquivos SQL em ordem pelo prefixo numérico e registra cada versão no SQLite. Para adicionar uma migração, crie o próximo arquivo em [migrations](internal/infra/sqlite/migrations/).

## Consultas SQL

Os endpoints seguem **router → controller → service → repository**. O [router central](internal/httpapi/router.go) registra as rotas de cada domínio, e o [Fx](internal/di/app.go) instancia as dependências e gerencia a inicialização e o encerramento. Escreva as consultas em [arquivos SQL](internal/infra/sqlite/queries/) e passe os parâmetros pelos métodos tipados gerados pelo sqlc. As [regras da API](../features/api-backend.md#camadas-da-api) descrevem as responsabilidades de cada camada.

Para regenerar o código após editar o SQL ou o schema, execute na pasta `api`:

```sh
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
go test ./...
```

Inclua o SQL e a saída gerada em `internal/infra/sqlite/sqlitequeries` na mesma mudança. O build da API usa esses arquivos Go e pode rodar sem o gerador instalado.
