# Regras de arquitetura da API

Toda nova funcionalidade da API deve seguir a divisão por camada e, dentro de cada camada, por módulo.

| Caminho | Responsabilidade |
| --- | --- |
| `transport/router.go` | Registra as rotas dos módulos e configura middlewares compartilhados. |
| `transport/<modulo>/routes.go` | Liga os endpoints do módulo aos controllers correspondentes. |
| `transport/<modulo>/<caso_de_uso>_controller.go` | Trata a requisição e a resposta HTTP de um caso de uso. Use um arquivo por controller, como `create_family_controller.go`. |
| `transport/<modulo>/dto.go` | Reúne os tipos HTTP de entrada e saída do módulo. |
| `application/<modulo>/<caso_de_uso>_service.go` | Implementa um caso de uso por arquivo, como `create_family_service.go`. As interfaces de persistência consumidas pelos services ficam no mesmo módulo de application. |
| `domain/<modulo>/` | Contém as entidades e regras de negócio do módulo, independentes de HTTP, Fx e SQLite. |
| `infra/<modulo>/` | Implementa os repositórios do módulo. As consultas de origem ficam em arquivos `.sql` e a saída do sqlc fica em `db/`. |
| `infra/configs/configs.go` | Declara as configurações em structs Go. Use a tag `env` para o nome da variável e `envDefault` quando houver um valor padrão. O Fx injeta a configuração carregada. |
| `infra/sqlite/` | Mantém a conexão, as migrações e o controle de versões do banco compartilhado. |
| `di/app.go` | Monta as dependências e o ciclo de vida com Fx. O `cmd/api/main.go` chama `di.NewApp().Run()`. |

O fluxo HTTP é **router → controller → service → repository**. O service chama o repositório por sua interface e usa o domínio quando o caso de uso envolve regras de negócio. O Fx conecta a interface à implementação de infraestrutura.

Crie os arquivos e as pastas conforme forem necessários. Ao alterar o SQL ou o schema, regenere o código com o comando documentado no [README](README.md#consultas-sql) e inclua a saída gerada na mesma mudança.

**Alterações nesta arquitetura exigem aprovação explícita do usuário antes da implementação.** Apresente a mudança proposta e o impacto nos módulos existentes, e aguarde a aprovação. A criação de uma feature que segue esta estrutura pode prosseguir normalmente.
