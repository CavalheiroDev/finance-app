# Feature: Transaction Registration

## Description
Process and save transactions to the database after parsing user messages or manual input.

## Registration Flow
1. **Parse message** → extract amount, category, description
2. **Show confirmation screen** → Display: "Lançar R$ 50,00 - Mercado?"
   - [ ] Sim
   - [ ] Não, editar
   - [ ] Categoria diferente
3. **User confirms** → Use the authenticated account as author and responsible member. Save the transaction and pending operation to the local Drift database
4. **App acknowledges locally** → Show "✓ Lançado" and the sync status
5. **Backend validates when online** → Saves to SQLite via the [sync protocol](device-sync.md)

## Manual Registration Option
- User can tap "+" button instead of using chat
- Full form: amount → category → description → date
- Category selection from predefined list
- Calendar picker for date

### Telas de Comprinhas

**Comprinhas** reúne as despesas da família. A lista agrupa as compras por dia, com descrição, categoria e valor. Para compras parceladas, a lista e o resumo de Início mostram a parcela que vence no mês exibido, com o valor daquela parcela e o rótulo **Parcela N de T**. Uma compra de R$ 125,00 em duas vezes aparece como **Parcela 1 de 2 · R$ 62,50** no primeiro mês e **Parcela 2 de 2 · R$ 62,50** no mês seguinte, conforme o vencimento da fatura. Compras de pagamento único mostram o valor integral. **+ Nova comprinha** aparece abaixo do conteúdo e acompanha o crescimento da lista. O mesmo atalho está no menu lateral. A referência de design está no arquivo **Finanças — Contas e Família**, no Penpot.

| Tela | Conteúdo e comportamento |
| --- | --- |
| Nova comprinha | Solicitar valor, categoria, descrição e data. Sugerir a data atual. Toda comprinha é uma despesa. A conta autenticada é registrada como autora e responsável automaticamente. |
| Pagamento na mesma tela | Mostrar Pix, débito e crédito em uma seção com fundo próprio (`#E8F2EA` no tema claro e `#252859` no escuro). Exibir **Cartão**, **Parcelas** e o resumo do parcelamento somente ao escolher **Cartão de crédito**. O seletor lista os cartões cadastrados na família e oferece **+ Adicionar cartão**, inclusive quando a lista estiver vazia. Ao salvar o novo cartão, selecioná-lo e voltar ao formulário com os dados da compra preservados. O bloco usa apenas o rótulo **Forma de pagamento** e o cadastro manual de Comprinhas registra juros totais de zero centavos. |
| Comprinha salva | Mostrar o valor, a descrição, a confirmação de gravação local e o estado real da sincronização. Para uma compra parcelada, mostrar o valor total e o resumo do parcelamento, como **2 parcelas de R$ 62,50**. Se houver diferença de centavos entre parcelas, informar as quantidades e valores correspondentes. **Ver comprinhas** abre a lista preenchida. |

**Salvar comprinha** valida os dados e grava a despesa e a operação pendente no Drift na mesma transação local. **Cancelar** volta à tela de origem. O protótipo mostra os estados de Pix, débito e crédito e demonstra a escolha e o cadastro de cartão com dados de exemplo. A referência usa quadros de 412 × 915 dp. No app, o conteúdo deve rolar e o campo em edição e a ação principal devem continuar acessíveis com o teclado aberto.

No modo de apresentação do Penpot, **Cadastrar primeira comprinha** parte da lista vazia e **Cadastrar outra comprinha** parte da lista preenchida. Em ambos, é possível escolher Pix, débito ou crédito, selecionar ou cadastrar um cartão, escolher uma ou duas parcelas e voltar à lista pela confirmação. O protótipo usa valores preenchidos para demonstrar a navegação.

O exemplo de crédito do desenho usa uma despesa de R$ 125,00 em 2 parcelas de R$ 62,50 sem juros. O cálculo segue as [regras de parcelamento do MVP](../specs/stage-1-mvp-spec.md#money-and-installment-rules).

## Transaction Data Structure
```json
{
  "id": "8535bce0-bd9c-4e15-84be-1babe46b8dd2",
  "organization_id": 1,
  "responsible_user_id": 1,
  "created_by_user_id": 1,
  "amount_cents": 5000,
  "category_id": 1,
  "description": "Gastei no supermercado",
  "date": "2024-01-15T14:30:00",
  "type": "expense",
  "created_at": "2024-01-15T14:30:00"
}
```

## Categories System
Predefined categories (editable):
- Mercado
- Restaurante
- Transporte (Combustível, Uber, etc.)
- Farmácia
- Lazer
- Salário/Rendimento
- Transferência

## Offline Support
- Transaction always saved locally (Drift/SQLite) first
- Queue for sync when connection restored
- "Pending" sync status indicator

## Backend Go Endpoint
```go
POST /transacoes
{
  "id": "8535bce0-bd9c-4e15-84be-1babe46b8dd2",
  "amount_cents": 5000,
  "category_id": 1,
  "description": "Gastei no supermercado"
}
```

**Response:** `{"status": "ok", "id": "8535bce0-bd9c-4e15-84be-1babe46b8dd2"}`
