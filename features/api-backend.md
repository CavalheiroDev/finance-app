# API do backend

Uma única API REST em Go com Gin atende os dois celulares. O SQLite roda no mesmo servidor, em um volume persistente. Room continua sendo o banco local de cada aparelho.

## Camadas da API

Os endpoints seguem o fluxo **router → controller → service → repository**. Os services definem as interfaces de persistência que consomem. A infraestrutura implementa essas interfaces, e o Fx conecta os construtores Go.

- **Router** (`api/internal/httpapi/router.go`) centraliza o registro dos endpoints. Cada domínio mantém suas rotas em um arquivo `*_routes.go`, que associa métodos e caminhos às funções do controller.
- **Controller** (`api/internal/httpapi/*_controller.go`) interpreta a requisição e converte o resultado do service em resposta HTTP.
- **Service** (`api/internal/service`) coordena os casos de uso e decide quais operações precisam ocorrer juntas. Depende do domínio quando o caso de uso exige regras de negócio.
- **Domain** (`api/internal/domain`) receberá as entidades e regras de negócio na entrega de Contas e Família. Essas regras usam tipos Go e ficam independentes de HTTP e SQLite.
- **Infra** (`api/internal/infra`) contém os adaptadores concretos. `infra/sqlite` implementa os repositórios e mantém a conexão, as migrações e as consultas.
- **Injeção de dependências** (`api/internal/di/app.go`) reúne os providers do Fx e os hooks de ciclo de vida. Aplica as migrações antes de iniciar o servidor HTTP. No encerramento, encerra o servidor antes de fechar o banco. O `cmd/api` chama `di.NewApp().Run()`.

O `GET /health` verifica a infraestrutura e serve de referência para os arquivos de rotas e controller. Crie pacotes e interfaces conforme forem necessários aos casos de uso.

As consultas ficam em arquivos `.sql` em `api/internal/infra/sqlite/queries`, agrupadas por assunto. O **sqlc** lê esses arquivos e o schema versionado e gera métodos Go tipados. Use `sqlc.arg(nome)` para nomear parâmetros quando o significado ou a ordem não forem evidentes. Os valores são vinculados pelo driver do SQLite. Faça alterações no SQL de origem e versione os arquivos gerados junto com ele. Consulte as [instruções de geração](../api/README.md#consultas-sql).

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
- Aceitar apenas os campos extraídos e confirmados nos lançamentos vindos de notificações. O processamento do texto original ocorre no Android.
