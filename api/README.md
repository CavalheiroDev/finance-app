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

As variáveis e os valores padrão são declarados nas tags da struct em [configs.go](infra/configs/configs.go). Uma variável ausente ou vazia usa o valor padrão definido ali.

| Variável | Valor padrão | Uso |
| --- | --- | --- |
| `FINANCE_HTTP_ADDR` | `127.0.0.1:8080` | Endereço de escuta |
| `FINANCE_DB_PATH` | `data/finance.sqlite3` | Caminho do arquivo SQLite, relativo ao diretório de execução |

Na inicialização, a API aplica os arquivos SQL em ordem pelo prefixo numérico e registra cada versão no SQLite. Para adicionar uma migração, crie o próximo arquivo em [migrations](infra/sqlite/migrations/).

## Consultas SQL

O [router central](transport/router.go) registra as rotas de cada módulo, e o [Fx](di/app.go) gerencia as dependências e o ciclo de vida. Escreva as consultas em arquivos SQL na infraestrutura do módulo, como [infra/health/queries.sql](infra/health/queries.sql), e passe os parâmetros pelos métodos tipados gerados pelo sqlc. Todas as features da API seguem as [regras de arquitetura](AGENTS.md).

Para regenerar o código após editar o SQL ou o schema, execute na pasta `api`:

```sh
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
go test ./...
```

Inclua o SQL e a saída gerada em `infra/<modulo>/db/` na mesma mudança. O build da API usa esses arquivos Go e pode rodar sem o gerador instalado.

## CI e distribuição do build

O [workflow da API](../.github/workflows/api.yml) roda nos PRs para a `main` e a cada push na `main`. Ele verifica o YAML, a formatação Go, a análise estática, as dependências e a saída do sqlc. Também roda os testes com detector de corrida, publica um relatório de cobertura e verifica vulnerabilidades Go e segredos no histórico.

Depois que todas as etapas passam em um push na `main`, a execução publica um `.tar.gz` com o binário Linux amd64 como artefato do GitHub Actions, identificado pelo commit. A instalação em um servidor fica na entrega de infraestrutura do MVP.
