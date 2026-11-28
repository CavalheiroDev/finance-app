# Feature: Transaction Registration

## Description
Process and save transactions to the database after parsing user messages or manual input.

## Registration Flow
1. **Parse message** → extract amount, category, description
2. **Show confirmation screen** → Display: "Lançar R$ 50,00 - Mercado?"
   - [ ] Sim
   - [ ] Não, editar
   - [ ] Categoria diferente
3. **User confirms** → Choose who is responsible and save the transaction and pending operation to the local Drift database
4. **App acknowledges locally** → Show "✓ Lançado" and the sync status
5. **Backend validates when online** → Saves to SQLite via the [sync protocol](device-sync.md)

## Manual Registration Option
- User can tap "+" button instead of using chat
- Full form: amount → category → description → date
- Category selection from predefined list
- Calendar picker for date

### Telas do lançamento manual

No protótipo, o fluxo **Entrada e cadastro** começa em Entrar e dá acesso aos caminhos de criação da Família ou entrada por convite. O fluxo **Primeiro lançamento** começa em Comprinhas vazias. A ação **+ Novo lançamento** está disponível com ou sem lançamentos. **Cancelar** volta ao estado de Comprinhas de origem e **Ver comprinhas**, após salvar, abre a lista preenchida. O protótipo demonstra o caminho de uma despesa no crédito com dados de exemplo.

O fluxo começa pelo botão **+** em **Comprinhas**. A referência usa 412 × 915 dp, com conteúdo rolável e ações no rodapé, acima da área segura. Quando o teclado abre, o campo em edição e a ação principal devem continuar acessíveis.

| Tela | Conteúdo e comportamento |
| --- | --- |
| Novo lançamento | Tipo, valor, categoria, descrição, data e responsável. Sugerir a data atual e a própria pessoa como responsável. **Continuar** valida os campos. **Cancelar** retorna a Comprinhas. |
| Pagamento | Para despesas, escolher Pix, débito ou crédito. No crédito, exibir cartão, número de parcelas, juros totais e resumo das parcelas. Pix e débito seguem para revisão sem esses campos. |
| Revisar lançamento | Mostrar valor com sinal e tipo, descrição, categoria, data, responsável e forma de pagamento. No crédito, mostrar cartão, parcelas e juros. **Voltar** preserva os dados. **Salvar lançamento** grava a transação e a operação pendente no Drift na mesma transação local. |
| Lançamento salvo | Confirmar que o lançamento foi salvo no aparelho e mostrar o estado real da sincronização. **Ver comprinhas** retorna à lista. As despesas aparecem em Comprinhas e as entradas ficam fora dessa lista. |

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
