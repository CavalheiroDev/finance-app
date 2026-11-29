# MVP Specification: Reports, Dashboards & Credit Cards

> **Escopo da entrega.** Gestão de cartões, cronograma de parcelas e faturas pertencem ao MVP. Relatórios, painel, visualizações e exportação ficam na fase 2. Consulte o [plano de desenvolvimento](../PLANO-DESENVOLVIMENTO.md).

## Objective
Define reporting, visual dashboards and credit card management for the [first release](stage-1-mvp-spec.md).

## Core Features

### 1. Reports & Dashboard
- [x] Summary cards at top of screen
- [x] Monthly spending trend (line chart)
- [x] Spending by category (bar chart / pie chart)
- [x] Income vs Expenses timeline
- [x] Time period selector: hoje, este mês, 30 dias, 90 dias, este ano, personalizado
- [x] Auto-generated insights: "Você gastou 30% mais com transporte"

### 2. Chart Components (fl_chart library)
- [x] **Line Chart**: Spending per day over last 30/90 days
  - X-axis: Days
  - Y-axis: Amount (R$)
  - Smooth lines, data points clickable
  
- [x] **Bar Chart**: Spending per category
  - Horizontal bars or vertical
  - Different colors per category
  - Show % of total above each bar
  
- [x] **Pie Chart**: Distribution of spending
  - Slices per category
  - Click slice → filter transactions
  - "Other" slice for small categories

- [x] **Data Tables** (alternative view)
  - Scrollable table with: Date | Description | Category | Amount
  - Sortable by any column
  - Filterable by period/category

### 3. API Endpoints for Reports

Use the [backend reporting endpoints](../features/api-backend.md#endpoints). The dashboard shows Family totals by default and allows filtering by member. The app computes summaries from Drift when offline, applying the same [financial rules](stage-1-mvp-spec.md#money-and-installment-rules).

### 3. Insights Auto-Generated
- "Você gastou R$ X a mais com [categoria] este mês vs mês passado"
- "Sua principal categoria de gasto é [categoria] (R$ X,XX)"
- "Média diária de gastos: R$ X,XX"
- "Projeção de fim de mês: R$ X,XX baseado nos padrões atuais"
- "Você usou X% do limite do cartão [nome]"

### 4. Credit Card Management (Full Version)
- [x] Cadastrar múltiplos cartões (Visa, Mastercard, Nubank, etc.)
- [x] Cada cartão tem: nome, brand, last_four, cor, limite, dia fechamento, dia vencimento
- [x] Listar todos os cartões em tela dedicada
- [x] Editar dados do cartão (menos número completo)
- [x] Arquivar cartão preservando o vínculo com transações antigas

### 5. Transaction Payment Method
- [x] Forma de pagamento: Débito/Pix | Crédito (com card selection)
- [x] Ao lançar via chat: perguntar "Forma de pagamento?"
- [x] Detecção automática de notificação: "Compra no Visa" → is_credit=true, card_id=Visa
- [x] Manual selection se não detectado automaticamente

### 6. Card Dashboard Integration
- [x] Card chip displays at top of transaction screen
- [x] "No Visa" / "No Mastercard" tag on relevant transactions
- [x] Card spending summary: "Visa: R$ 500,00 este mês | Limite: R$ 3.000,00"
- [x] Monthly bill view per card
- [x] Upcoming due date: "Vence em 3 dias" (if within 5 days)

### 7. Parcelamento (Installments)
- [x] Option to split transaction into N parcels
- [x] Each parcel gets own transaction or linked group
- [x] Total interest stored in integer cents, with zero for interest-free purchases
- [x] Impact on monthly budget calculation

### 8. Card and Installment Records

The Family owns each card and can identify one member as the holder. Store the credit limit in `limit_cents`. Purchases keep both their responsible member and card reference. A monthly bill shows its scheduled installments, each with amount in cents, due date and settlement status.

### 10. UI/UX Enhancements
#### Dashboard Redesign
- Larger summary cards with trend arrows (▲/▼)
- Quick period tabs: "1M" "3M" "6M" "1Y"
- Pull-to-refresh triggers data + sync

#### Transaction Screen
- Payment method tag shown: "💳 Visa" / "💳 Mastercard" / "💰 Débito"
- Installment indicator: "2x sem juros" or "3x com juros R$ 10,00"
- Swipe actions: "Editar" / "Excluir" / "Parcelar"

#### Categories Management (Enhanced)
- Grid of category chips with colors/icons
- Search bar to find category
- Option "Criar nova categoria" 
- Merge duplicate categories

#### Settings Screen
- Theme: Dark/Light mode switch
- Sync settings: "Sincronizar via Wi-Fi apenas"
- Notification permission toggle
- About: Version, termos de uso

### 11. Privacy & Data Management
- [x] Clear all data option in settings
- [x] "Modo falso" - shows dummy data when handing phone to someone
- [x] Export data: JSON/CSV export from settings
- [x] Delete account: revoke sessions and remove personal login data and local records after confirmation. Preserve shared transactions and their attribution as an inactive member in the Family.

### 12. Out of Scope
- ❌ Investimentos (ações, criptomoedas, renda fixa)
- ❌ Gestão geral de contas a pagar
- ❌ Empréstimos e financiamentos
- ❌ Seguros e planos de saúde
- ❌ Integração com SPC/Serasa
- ❌ Cálculo de IR/impostos
- ❌ múltiplas moedas (somente R$)
- ❌ Importação de extratos bancários (incluindo CSV)

## Backend

See the [API contract](../features/api-backend.md#endpoints) for card and report endpoints. SQLite stores cards, purchase schedules and settlement status. Monetary response fields use integer cents, for example `total_gasto_cents`, `saldo_liquido_cents` and `limite_cents`.

## Technical Requirements
- **Charts**: fl_chart library (Flutter)
- **Backend**: Shared Go API
- **Frontend**: Flutter + fl_chart integration
- **Database**: SQLite on the server and Drift on the app
- **Performance**: Index queries for reports, pagination

## Acceptance Criteria
- [ ] Dashboard shows correct summary cards with live data
- [ ] Charts render correctly with transaction data
- [ ] Period and member selectors filter all data correctly
- [ ] Insights generated and displayed
- [ ] Cards can be added/edited/deleted
- [ ] Transaction payment method detected/selected
- [ ] Installments appear in the monthly card bill view and affect the monthly budget
- [ ] Export data works (JSON/CSV)
- [ ] Dark mode compatible for all charts
- [ ] Performance: lists load < 1s even with 100+ transactions

## Success Metrics
- Usuário consegue ver "para onde o dinheiro está indo" em < 2 taps
- Tempo para gerar relatório mensal: < 30 segundos
- Taxa de uso de cartões: > 50% das transações têm card associado
- Satisfação: "Consigo planejar melhor meus gastos"

## Implementation Tasks
1. Add report endpoints to Go backend
2. Integrate fl_chart in the Flutter app
3. Create dashboard Flutter widgets
4. Implement category/chart data mapping
5. Add card CRUD UI screens
6. Include installments in card reports and the monthly bill view
7. Test all screens on real devices
8. Polish UI/animations and error states
