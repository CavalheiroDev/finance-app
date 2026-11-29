# MVP Specification: Chat, Transactions & Income

> **Escopo da entrega.** O MVP inclui chat, Comprinhas, categorias padrão e parcelamento. Renda e holerite, categorias personalizadas e renegociação passam para a fase 2. Consulte o [plano de desenvolvimento](../PLANO-DESENVOLVIMENTO.md).

## Objective
Deliver the first private Android release for the couple. The [feature overview](../features/visao-geral.md#escopo-da-primeira-versão-mvp) and development plan define the first-release scope.

- This document covers chat, transactions, income and installments.
- [Sync & Notifications](stage-2-sync-notifications-spec.md) covers the shared data between devices and notification-based suggestions.
- [Reports, Dashboards & Credit Cards](stage-3-reports-cards-spec.md) covers reporting, card management and data export.

## Core Features

### 1. Chat Interface
- [x] Screen with scrollable message area
- [x] Input field with send button + microphone icon
- [x] Message bubbles: user (right) vs system (left)
- [x] Quick actions suggestions based on parsed content
- [ ] Voice input for chat

### 2. Message Parsing (NLP)
- [x] Regex to extract amount: `R\$?\s*([0-9.,]+)`
- [x] Category detection keywords:
  - mercado/supermercado → "mercado"
  - restaurante/comida → "restaurante" 
  - transporte → "transporte"
  - farmácia → "farmácia"
  - outros (manual selection)
- [x] Fallback when parsing fails
- [x] Date: use current date/time

### 3. Transaction Registration with Parcelamento
- [x] Parse message → show confirmation
- [x] Confirmation screen: "Lançar R$ 50,00 - Mercado? [Sim] [Não]"
- [x] **NEW: Pergunta sobre forma de pagamento** - "Forma de pagamento? [Débito/Pix] [Crédito]"
- [x] **NEW: Se Crédito, perguntar quantas parcelas** - "Quantas parcelas? [1x] [2x] [3x] [6x] [12x]"
- [x] **NEW: Se Crédito com juros** - "Há juros? [Sim] [Não]" + valor dos juros
- [x] Manual "+" button for full form entry
- [x] Save to local Drift DB
- [x] Sync with the Go backend when online

### 4. Salary Management
- [x] First launch prompt: "Defina seu salário mensal"
- [x] Input: R$ amount, period selector (monthly/bi-weekly/weekly)
- [x] Save locally + backend
- [x] Display card on dashboard: "Salário: R$ 3.000,00"
- [x] Calculations: saldo líquido = salário - gastos
- [ ] Import a payslip PDF on-device and confirm the detected salary before saving. See [salary management](../features/salary-management.md#pdf-holerite-reading-mvp).

### 5. Accounts and Family

- Each spouse signs in with an individual account. The first creates a Family and invites the second.
- All records are scoped to a Family. The app offers individual and combined views.
- On-device unlocking is independent of the server session. See [accounts and access](../features/authentication.md).

### 6. Backend

- Single Go/Gin API with SQLite and versioned SQL migrations. See [backend API](../features/api-backend.md).

### 7. Local Database (Drift)
- [x] Tabela: transactions (IDs, attribution, amount_cents, category, description, date, payment_method, parcelas, interest_cents)
- [x] Tabela: salary (member, amount_cents, period)
- [x] Tabela: categories (id, name, color, icon)
- [x] Offline first: funciona sem internet, sync quando online

## Data Models

- `users`, `organizations` and `organization_memberships` identify the two accounts and their shared Family.
- Transactions use a UUID generated on the device and include `organization_id`, `responsible_user_id`, `created_by_user_id`, `amount_cents`, `category_id`, description, purchase date, type, payment method, optional `card_id`, installment count and `interest_cents`.
- Each salary belongs to one member within the Family and includes `amount_cents` and a pay period. Each member can change their own salary. The Family view combines both salaries and shows each contribution.
- Categories and cards belong to the Family. A card may identify a member as its holder.
- The server tracks record versions, processed operations and a change log per Family. The Drift database additionally stores the pending operations and the last applied cursor. See [sync protocol](../features/device-sync.md).

## Money and installment rules

- Store and transmit monetary values as signed 64-bit integers in cents. Format as reais at the UI boundary. Parse Brazilian decimal notation directly into cents.
- For a credit purchase, `amount_cents` is the principal and `interest_cents` is the total interest. Split their sum over the installments. Divide using integer arithmetic and distribute any remaining cents one by one across the earliest installments.
- Assign the first installment to the billing cycle determined by the purchase date and card closing day. Purchases on the closing day enter that cycle. Use the first configured due date after closing, then advance one billing cycle per installment. If the configured day does not exist in a given month, use the last day of that month. The balance uses the month of the bill's due date. For a card without closing and due dates, start in the purchase month.
- The monthly balance subtracts only the installments due in that month, plus other expenses in the period. The purchase detail shows the full purchase and the schedule. Paying the card bill settles those charges without recording a second expense. Transfers between Family accounts do not change the combined balance.
- Report the unsettled installments and their remaining amount separately from the monthly balance. Preserve the schedule for past purchases when editing a card's closing date.

## UI Flow

### First Launch
1. Create an individual account and start a Family or join using an invitation.
2. Set the member's salary and period.
3. Open the main chat screen. Existing members can sign in to restore their Family data.

### Daily Usage - Fluxo de Compra no Chat
```
1. User types: "Gastei R$ 100 no restaurante no Visa"
    ↓
2. App parses: amount=100, category=restaurante, has_credit_card=true
    ↓
3. App shows confirmation + perguntas:
   "Lançar R$ 100,00 - Restaurante no Visa?
    Forma de pagamento: [Débito/Pix] [Crédito]"
    (User taps Crédito)
   
   "Quantas parcelas? [1x] [2x] [3x] [6x] [12x]"
    (User selects 3x)
   
   "Há juros? [Sim] [Não]"
    (User selects Não)
   
   ↓
4. Salva a compra no cartão Visa: amount_cents=10000, installment_count=3, interest_cents=0
    ↓
5. Chat shows: "✓ R$ 100,00 - Restaurante no Visa (3x sem juros)"
    ↓
6. Dashboard atualiza: "Saldo: R$ 2.966,66" (se a primeira parcela vencer neste mês, desconta R$ 33,34; as outras são de R$ 33,33 cada)
```

### Edit Salary
1. Dashboard → Tap on salary card
2. Or: Settings → "Renda Mensal"
3. Edit amount/period → Save

## Acceptance Criteria (MVP)

- [ ] Each person can sign in to their own account and join the same Family by invitation
- [ ] History and reports can switch between members and Family totals
- [ ] User can type message in chat → Transaction parsed
- [ ] Confirmation screen appears with detected data
- [ ] **NEW: Perguntas sobre forma de pagamento e parcelas aparecem**
- [ ] Tapping "Sim" saves transaction to local DB
- [ ] Transaction appears in history with info de parcelamento
- [ ] Salary displayed on dashboard
- [ ] Salary can be edited in settings
- [ ] Chat accepts voice input
- [ ] A supported payslip PDF suggests a salary for confirmation before saving
- [ ] App works offline (local DB)
- [ ] Backend API responds correctly (tested with Postman)
- [ ] **NEW: Tela de parcelas ativas mostra quantas parcelas estão em aberto**
- [ ] **NEW: Cálculo de valor restante a pagar é exibido corretamente**

## Success Metrics
- Tempo para lançar uma transação: < 40 segundos (com 2 perguntas extras)
- Taxa de sucesso no parse: > 80% das mensagens comuns
- Satisfação do usuário: "Fácil de usar para registro diario e controle de cartão"
- Zero dados enviados para terceiros (app pessoal apenas)
- **NOVO**: Usuário consegue ver "quanto ainda falta pagar" em parcelas após lançamento

## Technical Requirements
- **Backend**: Go 1.27+, Gin, SQLite
- **Frontend**: Flutter 3.50+ (Dart 3.14) com Riverpod e Material 3
- **Local DB**: Drift (SQLite) com drift_flutter
- **Auth**: Individual accounts with a Family invitation
- **Deploy**: Docker recommended, ou VPS simples
- **Testing**: Unit tests > 80% coverage, manual testing by couple

## Implementation Tasks
1. Setup Go project structure (com fields parcelas/juros)
2. Create the server SQLite schema and SQL migrations
3. Implement individual account login, enrollment and Family invitations
4. Implement transaction CRUD endpoints (com novos fields parcelas/juros)
5. **NOVO**: Implement endpoint `/transacoes/parcelas/ativas`
6. Implement salary endpoints
7. Create the Flutter chat UI with text and voice input and the installment prompts
8. Implement message parser in Dart (regex + detecção de crédito/parcelas)
9. Implement local Drift DB (com novos campos)
10. Implement on-device payslip PDF import and salary confirmation
11. Wire everything together (flow de perguntas no chat)
12. Test end-to-end flow (com cenários: 1x sem juros, 3x sem juros, 6x com juros)
