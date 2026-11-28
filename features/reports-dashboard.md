# Feature: Reports & Dashboard

## Description
Visualize spending patterns, trends and summaries. The default view shows the Family total. A member filter switches the dashboard to individual income and expenses.

## Dashboard Components
### 1. Summary Cards (Top Row)
- **Total Gasto Mês**: R$ X,XX (vs mês anterior)
- **Total Entrada Mês**: R$ X,XX
- **Saldo Líquido**: R$ X,XX
- **Quantidade de Transações**: X this month

### 2. Spending by Category (Bar Chart)
- Horizontal bars showing spend per category
- Click to drill-down to transactions
- Color-coded by category
- Show % of total

### 3. Recent Transactions List
- Last 7-10 transactions
- Quick stats underneath

### 4. Trend Arrows
- "▲ 15% vs mês passado" or "▼ 5%"
- Hover/tooltip for details

## Chart Types
### Monthly Spending Trend (Line Chart)
- X-axis: Days of month
- Y-axis: Amount spent per day
- Multiple lines if comparing months

### Category Pie Chart
- Spending distribution per category
- Slice percentages
- Click = filter transactions by category

### Income vs Expenses Timeline
- Dual line: income flowing in, expenses flowing out
- Net position over time

## Time Periods
- **Hoje** (Today)
- **Este Mês** (This Month)
- **Últimos 30 dias**
- **Últimos 90 dias**
- **Este Ano**
- **Personalizado** (Date range picker)

## Backend Go Endpoints
```go
GET /relatorios/resumo?periodo=mes
GET /relatorios/por-categoria?periodo=mes
GET /relatorios/tendencia?periodo=3meses
```

**Response Example:**
```json
{
  "total_gasto_cents": 85050,
  "total_entrada_cents": 300000,
  "saldo_liquido_cents": 214950,
  "por_categoria_cents": {
    "mercado": 25000,
    "restaurante": 18000,
    "transporte": 12000,
    "lazer": 8000,
    "outros": 22050
  },
  "transacoes_recentes": []
}
```

## Insights Auto-Generated
- "Você gastou 30% a mais com transporte este mês"
- "Sua principal categoria de gasto: Mercado"
- "Média diária: R$ X,XX"
- "Próximas faturas estimadas baseadas em padrões"

## Design Notes
- Use established chart library (MPAndroidChart for Android)
- Dark mode compatible colors
- Accessible: screen reader labels for charts
- Animations on data refresh
- "No data" state with friendly message
