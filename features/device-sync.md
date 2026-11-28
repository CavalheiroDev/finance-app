# Sincronização da Família

O Drift é a fonte que o app lê para mostrar histórico e painéis. Cada aparelho tem uma cópia local da Família e uma fila persistente de alterações. A API Go mantém o estado compartilhado em um arquivo SQLite no servidor.

## Fluxo

1. Ao confirmar uma alteração, gravar o registro e a operação pendente na mesma transação do Drift. O aparelho gera um UUID para o novo registro e outro para a operação.
2. Enviar operações pendentes ao abrir o app, ao tocar em “Sincronizar agora” ou em segundo plano pelo pacote workmanager quando houver conexão. Em caso de falha, repetir com os mesmos identificadores.
3. O servidor confere a sessão e a versão de origem. Na mesma transação SQLite, grava a alteração, o resultado da operação e o evento no histórico de mudanças. Um reenvio retorna o resultado anterior, sem repetir a alteração.
4. Baixar as mudanças da Família com um cursor emitido pelo servidor. Aplicar cada página e avançar o cursor na mesma transação local. Uma exclusão chega como evento explícito e retira o registro das consultas locais.
5. Mostrar última sincronização, alterações pendentes e conflitos que aguardam revisão.

Enviar as operações de um mesmo registro em ordem. Quando uma edição local depende de outra ainda pendente, usar a versão confirmada da operação anterior. Ao baixar mudanças, preservar a edição local pendente até ela ser confirmada ou revisada.

## API

- `GET /sync?cursor=<cursor>` retorna `changes`, `next_cursor` e `has_more`. Cada evento informa o tipo, ID da entidade, versão e dados atualizados ou exclusão. O primeiro acesso usa cursor vazio para carregar a Família.
- `POST /sync` recebe operações com `operation_id`, `entity_type`, `entity_id`, `action`, `base_version` e os campos alterados. A resposta identifica cada operação como aplicada, rejeitada ou em conflito e informa a versão atual quando aplicável.
- Transações, categorias, renda e cartões sincronizam. Credenciais, biometria, preferências locais e texto original de notificações ficam fora da sincronização.

## Conflitos e compras repetidas

- Cada edição ou exclusão informa a última versão conhecida do registro. Se os dois celulares alterarem a mesma versão, o servidor preserva a versão já aceita e devolve um conflito. O app conserva a alteração pendente e deixa a pessoa manter o dado atual ou aplicar a edição revisada sobre a versão mais recente. Outras operações podem sincronizar enquanto o conflito aguarda.
- O ID da operação impede duplicatas causadas por reenvio. Dois gastos com o mesmo valor continuam sendo registros distintos. O app pode sinalizar uma possível duplicata, e a decisão de excluir fica com a pessoa.
