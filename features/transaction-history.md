# Feature: Transaction History

## Tela Comprinhas

O título visível da tela é **Comprinhas**. A tela lista compras e despesas. Entradas, incluindo salário, e transferências ficam fora desta lista.

- **Estado vazio.** Mostrar o título e a mensagem “Nenhuma comprinha por aqui.” no topo. Posicionar o botão **Ver família** mais abaixo, com um espaço maior após a mensagem.
- **Com lançamentos.** Mostrar a lista abaixo do título, agrupada por data, com as compras mais recentes primeiro. Cada linha mostra descrição, categoria e forma de pagamento à esquerda, e valor com sinal à direita. No crédito, identificar o cartão usado pelo nome. Para outros métodos, usar o nome da forma de pagamento, como Pix ou Débito. Aplicar também nos resultados filtrados e no resumo de Início. Separar as linhas com divisores discretos. Posicionar **Ver família** depois da última transação, dentro da mesma área rolável. Conforme entram lançamentos, o botão desce com a lista e pode exigir rolagem para aparecer.

### Filtros da lista

- O botão **Filtros** abre uma tela com **Mês**, **Pessoa** e **Forma de pagamento**. Ao escolher **Cartão de crédito**, exibir também **Cartão** com todos os cartões cadastrados na família. **Todas** e **Todos os cartões** deixam o respectivo filtro sem restrição. Ao trocar para Pix ou débito, limpar e ocultar o filtro de cartão. Cada campo mostra o valor selecionado ao lado do rótulo e abre uma lista rolável, como os seletores de cartão e parcelas. Exibir o mês e o ano no formato **MM/AAAA** no campo, nas opções e no resumo dos filtros. O padrão é **Toda a família** e o mês atual. Os filtros podem ser combinados e aplicados juntos.
- **Aplicar filtros** volta à lista com o resultado, o resumo da seleção e a contagem de filtros ativos. Para compras parceladas, o mês considera o vencimento de cada parcela. O filtro de pessoa usa a pessoa responsável pela compra.
- Quando a combinação estiver sem resultados, mostrar uma mensagem com o recorte e oferecer **Limpar filtros**. Limpar restaura a família inteira, o mês atual e todas as formas de pagamento.
- O protótipo usa Raquel como membro de exemplo e permite alternar entre **11/2026** e **10/2026**. O protótipo também demonstra os filtros de Pix, débito, crédito e cartão com a seleção padrão de pessoa e mês. No app, as listas usam os dados disponíveis e a mudança em um filtro preserva as outras seleções compatíveis.

### Detalhe, edição e exclusão

- Uma seta discreta à direita do valor indica que a linha inteira é clicável, inclusive em **Últimas comprinhas**. Tocar na linha abre o detalhe com descrição, total, categoria, data, responsável e forma de pagamento. Para crédito parcelado, mostrar o cartão, cada parcela com seu mês de vencimento, destaque para a parcela do mês exibido e o total em aberto.
- **Editar comprinha** abre o formulário preenchido. Antes de qualquer parcela ser paga, é possível alterar valor, forma de pagamento, cartão e quantidade de parcelas. **Forma de pagamento** oferece Pix, débito e cartão de crédito. No crédito, é possível alterar o cartão e a quantidade de parcelas. Ao mudar para Pix ou débito, ocultar os campos de cartão e parcelas. **Salvar alterações** atualiza a forma de pagamento e recalcula as parcelas e os valores das faturas afetadas, quando aplicável. A lista volta com a compra atualizada. **Cancelar** descarta as mudanças e retorna ao detalhe.
- Quando houver parcelas pagas, a edição permite corrigir somente **Descrição** e **Categoria**. Valor, data, forma de pagamento, cartão e parcelas ficam bloqueados. Salvar mantém o cronograma, o saldo em aberto e os valores das faturas já pagas. Renegociar parcelas em aberto é um fluxo separado, fora desta entrega.
- **Excluir comprinha** abre uma confirmação. Se houver parcelas, informar que a exclusão abrange a compra inteira e suas parcelas. **Cancelar** fecha a confirmação e mantém o detalhe aberto. Ao confirmar, voltar à lista sem a compra.
- No Penpot, o exemplo **Mercado** demonstra o detalhe parcelado, uma alteração de descrição, a troca de crédito para Pix ou débito, a alteração de duas parcelas para uma e a exclusão. Ao mudar de 2 × R$ 62,50 para 1 × R$ 125,00 no protótipo, a lista passa a mostrar o valor integral, e o detalhe mantém o cartão e mostra o novo parcelamento. Os dados do protótipo são preenchidos para demonstrar os caminhos.
- No Penpot, o exemplo **Notebook** demonstra a edição com parcelas pagas: o detalhe mostra o cronograma cortado pela rolagem com o botão **Editar comprinha** sempre visível abaixo, a edição limita os campos a descrição e categoria com um único quadro **Pagamento · somente leitura** que mostra o cartão usado, o valor, as parcelas e o saldo, e salvar volta ao detalhe com a descrição corrigida e a confirmação **Alterações salvas**.

## Description
Display chronological list of all recorded transactions with filtering and search capabilities.

## Screen Components
- **FilterToolbar**: Period (today/this week/this month/all time) + category filter
- **TransactionList**: Scrollable list of transactions
- **TransactionItem**: Swipe actions + tap to detail
- **SearchBar**: Search by description/amount
- **Empty State**: When no transactions exist

## Transaction Item Layout
```
[Date] [Category Icon] [Description] [Amount R$ -X,XX]
```
- Date: Relative ( "há 2 dias" ) or exact
- Category: Colored icon (mercado = 🛒, restaurante = 🍽️, etc.)
- Amount: Red for expenses, green for income
- Swipe left: Delete / Edit options

## Filtering Options
- **Period**: Today, This week, This month, Custom range, All time
- **Member**: Family total or one responsible member
- **Category**: All + predefined categories
- **Type**: Expenses (Comprinhas)
- **Search**: Free text in description

## Stats Summary (Top of Screen)
- Total gasto este mês: R$ X,XX
- Total economizado: R$ X,XX
- Quantidade de transações: X
- Principal categoria: Mercado (R$ X,XX)

## Daily/Monthly Views
- **Day view**: Transactions of specific day + daily total
- **Month view**: Calendar grid + weekly breakdown
- **Category view**: Bar chart of spending per category

## Backend Integration
Go endpoint to fetch transactions:
```go
GET /transacoes?periodo=mes&categoria=mercado
```
Response: Paginated list of transactions with pagination cursor.

## Offline First
- Local Drift database stores last synced transactions
- Pull-to-refresh triggers sync with backend
- Show "X mais sincronizados" indicator

## Design Notes
- Consistent swipe gestures (Flutter Dismissible, Material Design patterns)
- Accessible contrast ratios
- Quick actions: "Today", "This month" buttons prominent
