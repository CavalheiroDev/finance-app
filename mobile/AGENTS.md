# Regras de arquitetura do app

Toda nova funcionalidade do app deve seguir a divisão por camada e, dentro de cada camada, por módulo. O padrão espelha a [arquitetura da API](../api/AGENTS.md): o Riverpod faz o papel de injeção de dependências que o Fx faz no backend.

| Caminho | Responsabilidade |
| --- | --- |
| `lib/main.dart` | Inicia o app com `ProviderScope` e a raiz de widgets. |
| `lib/presentation/app.dart` | Mantém o `MaterialApp` e o `GoRouter` com as rotas nomeadas. Cada tela nova ganha sua rota aqui. |
| `lib/presentation/<tela>/` | Contém as telas e widgets da interface, um arquivo por widget ou tela. Telas observam providers e não falam com infraestrutura. |
| `lib/application/<modulo>/providers.dart` | Mantém os providers do módulo: services, streams expostos às telas e a ligação com os repositórios. |
| `lib/application/<modulo>/<caso_de_uso>_service.dart` | Implementa um caso de uso por arquivo, como `save_transaction_service.dart`. As interfaces de persistência consumidas pelos services ficam no mesmo módulo de application. |
| `lib/domain/<modulo>/` | Contém as entidades e regras de negócio do módulo, independentes de widgets, Riverpod, Drift e HTTP. |
| `lib/infra/<modulo>/providers.dart` | Liga a interface de persistência do módulo à implementação de infraestrutura. |
| `lib/infra/<modulo>/` | Implementa os repositórios do módulo sobre Drift, dio, workmanager ou secure storage. |
| `lib/infra/database/app_database.dart` | Mantém as tabelas Drift, a versão do schema e as migrations. Os testes substituem o `databaseProvider` por um banco em memória ou arquivo temporário. |

O fluxo é **presentation → service → repository**, e o service só conhece o repositório pela interface declarada no módulo de application. Os valores monetários são inteiros em centavos e os identificadores são UUIDs gerados no aparelho, conforme a spec do MVP.

Ao alterar tabelas ou consultas do Drift, gere o código com o comando documentado no [README](README.md#código-gerado) e inclua a saída gerada na mesma mudança. O CI confere que o código gerado está atualizado.

**Alterações nesta arquitetura exigem aprovação explícita do usuário antes da implementação.** Apresente a mudança proposta e o impacto nos módulos existentes, e aguarde a aprovação. A criação de uma feature que segue esta estrutura pode prosseguir normalmente.
