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
