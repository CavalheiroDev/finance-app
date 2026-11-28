# API do backend

Uma única API REST em Go com Gin atende os dois celulares. O SQLite roda no mesmo servidor, em um volume persistente. O Drift continua sendo o banco local de cada aparelho.

## Camadas da API

As pastas na raiz da API representam as camadas. Dentro de cada camada, os arquivos são agrupados por módulo. Os endpoints seguem o fluxo **router → controller → service → repository**, com injeção de dependências via Fx.

- `api/transport/router.go` registra as rotas. Cada módulo mantém `routes.go`, um controller por caso de uso e os tipos HTTP em `dto.go` quando necessários.
- `api/application/<modulo>/` mantém um service por caso de uso e as interfaces de persistência usadas pelos services. `api/domain/<modulo>/` mantém as entidades e regras de negócio.
- `api/infra/<modulo>/` mantém os repositórios e as consultas do módulo. `api/infra/sqlite/` concentra a conexão e as migrações compartilhadas.
- `api/di/app.go` conecta as dependências. O Fx aplica as migrações antes de iniciar o HTTP e encerra o servidor antes de fechar o banco.

O `GET /health` é a primeira referência dessa estrutura. Todas as novas funcionalidades da API devem seguir as [regras de arquitetura](../api/AGENTS.md). Qualquer mudança no desenho exige aprovação explícita antes da implementação.

O **sqlc** gera métodos Go tipados em `infra/<modulo>/db/` a partir das consultas `.sql` e do schema versionado. Use `sqlc.arg(nome)` para nomear parâmetros quando o significado ou a ordem não forem evidentes. Os valores são vinculados pelo driver do SQLite. Consulte as [instruções de geração](../api/README.md#consultas-sql).

## Persistência

- O schema e suas mudanças são aplicados por migrações SQL versionadas.
- O SQLite usa chaves estrangeiras habilitadas, modo WAL e transações para manter registros, operações processadas e histórico de mudanças consistentes.
- O volume deve sobreviver à recriação da API. O backup usa um snapshot consistente do SQLite.
- Valores monetários são inteiros de 64 bits em centavos no banco e inteiros no JSON, em campos com sufixo `_cents`. O app converte para reais para exibição.
- Registros compartilhados pertencem a uma organização. O modelo e as regras financeiras estão na [spec do MVP](../specs/stage-1-mvp-spec.md).

## Endpoints

- Contas e Família: `POST /auth/register`, `POST /auth/login`, `POST /familia/convites` e `GET /familia` para consultar os membros.
- Transações: `GET /transacoes`, `POST /transacoes`, `GET /transacoes/:id`, `PUT /transacoes/:id` e `DELETE /transacoes/:id`.
- Parcelas: `GET /transacoes/parcelas/ativas?periodo=mes`.
- Renda: `GET /salario` retorna a renda da própria conta e `POST /salario` cadastra ou atualiza essa renda. Os relatórios podem consolidar as duas rendas ou filtrar por membro.
- Categorias: `GET /categorias`, `POST /categorias`, `PUT /categorias/:id` e `DELETE /categorias/:id`.
- Cartões: `GET /cartoes`, `POST /cartoes`, `GET /cartoes/:id`, `PUT /cartoes/:id`, `DELETE /cartoes/:id` e `GET /cartoes/:id/relatorio?periodo=mes`.
- Relatórios: `GET /relatorios/resumo`, `GET /relatorios/por-categoria`, `GET /relatorios/tendencia` e `GET /relatorios/por-pagamento`. Histórico e relatórios aceitam `member_id` para filtrar pelo responsável. A consulta sem filtro retorna a visão da Família.
- [Sincronização](device-sync.md): `GET /sync?cursor=<cursor>` e `POST /sync`. Alterações aceitas pela API usam as mesmas validações e aparecem no mesmo histórico de mudanças.

## Validação

- Verificar sessão e associação à Família em cada operação protegida.
- Validar que valor, cartão, responsável e categoria sejam válidos para o lançamento. O valor da transação é positivo. O tipo indica entrada, saída ou transferência.
- Retornar `401` para sessão inválida, `403` para operação sem autorização, `404` para recurso indisponível, `409` para versão desatualizada e `422` para dados inválidos. Aplicar limite de tentativas no login e nos convites.
- Aceitar apenas os campos extraídos e confirmados nos lançamentos vindos de notificações. O processamento do texto original ocorre no app Flutter.
