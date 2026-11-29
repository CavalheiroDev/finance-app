# Feature: Credit Card Management

## Description
Allows users to register credit cards and track transactions made with them. Distinguishes between debit/Pix transactions vs credit card transactions, and which specific card was used.

## Why This Feature Matters
- Credit card transactions delay payment to future month
- Different cards may have different limits, benefits, due dates
- Important for accurate monthly budgeting and reports
- Helps track spending patterns per card

## Card Registration (MVP)

### Card Data Structure
```json
{
  "id": 1,
  "organization_id": 1,
  "holder_user_id": 1,
  "name": "Visa Platinum",
  "brand": "visa",     // visa, mastercard, etc.
  "last_four": "4242",
  "limit_cents": 500000,
  "billing_day": 10,   // day of month billing closes
  "due_day": 15,       // day payment due
  "color": "#3B82F6",
  "icon": "💳"
}
```

### Registration Screen
- **Floating Action Button** "+ Adicionar Cartão" 
- **Card fields**:
  - Nome (Visa, Mastercard, Nubank, etc.)
  - Últimos 4 dígitos (opcional, para identificação)
  - Cor personalizada
  - Ícone/emoji
- **Limite de crédito** (opcional, informativo)
- **Dia de fechamento** e **dia de vencimento** (opcional)

### Validation
- Card name required
- Last four: optional, but if provided must be 4 digits
- Brand can be inferred from first digits or user selects

### API Endpoints (Go Backend)
```go
GET    /cartoes              # List Family cards
POST   /cartoes              # Create new card
DELETE /cartoes/:id          # Archive card
```

O seletor de cartões em [Nova comprinha](transaction-registration.md#telas-de-comprinhas) reutiliza o cadastro. Após salvar, o cartão novo fica selecionado e a pessoa volta à compra com os dados preservados.

## Telas de cartões e faturas

- Os atalhos **Cartões** e **Faturas** no menu lateral abrem a lista, que mostra os cartões da Família com nome, final e valor da fatura do mês. Tocar no cartão abre seus dados, incluindo titular, fechamento e vencimento. Cada cartão tem o botão secundário **Faturas**, com contorno e sem preenchimento, dentro do próprio bloco. **+ Adicionar cartão** mantém o estilo de ação principal. Ele abre a fatura do mês, inclusive o estado sem lançamentos para um cartão novo.
- A tela de fatura usa o mês e o ano selecionados como único título, por exemplo **Novembro de 2026**. Abaixo, mostra o cartão, o gráfico por competência, o total, o vencimento e a situação. Cada linha exibe o valor da parcela daquele ciclo e sua posição no parcelamento. Tocar na linha abre o detalhe da comprinha. **Voltar** retorna à fatura.
- O gráfico **Total por mês** reúne as faturas do mesmo cartão em um único gráfico de barras com linha de base e escala compartilhadas. Mostrar o total em reais acima de cada barra e a competência em **MM/AAAA** abaixo. A barra selecionada fica em destaque e o detalhe abaixo mostra a fatura desse mês. No Flutter, arrastar horizontalmente explora meses anteriores ou seguintes. Tocar em uma barra seleciona a competência e atualiza o detalhe. No Penpot, o toque nas barras dos meses vizinhos demonstra a navegação entre **10/2026**, **11/2026** e **12/2026**.
- **Cartões arquivados**, na lista de cartões, abre uma lista separada. **Faturas** abre a consulta do cartão arquivado, com a mesma navegação de meses. Se ainda não houver cartões arquivados, mostrar o estado vazio.
- **Registrar pagamento** abre uma confirmação com a competência e o valor. Confirmar marca a fatura como paga e dá baixa nas parcelas desse ciclo conforme as regras do MVP, sem duplicar a despesa. A projeção do mês seguinte continua disponível.
- No Penpot, o cartão de exemplo usa a fatura de 11/2026, com **Mercado · Parcela 1 de 2**, no valor de R$ 62,50. Um segundo exemplo, **Cartão pessoal**, mostra **Notebook · Parcela 7 de 12**, no valor de R$ 100,00. O detalhe lista os 12 vencimentos em MM/AAAA, distingue parcelas pagas, do mês e a vencer, e exibe quantidade paga e saldo em aberto. Ao baixar a fatura de novembro, o exemplo passa de seis para sete parcelas pagas e de R$ 600,00 para R$ 500,00 em aberto. Quando há parcelas pagas, o detalhe oferece **Editar comprinha** para corrigir a descrição ou a categoria, com os dados de pagamento bloqueados. A edição abre com a descrição e a categoria preenchidas e um bloco de pagamento apenas para leitura, resumindo cartão, valor, parcelas e saldo em aberto. **Salvar alterações** volta ao detalhe com os dados corrigidos — o exemplo de **Notebook** passa a **Notebook para estudos** —, e **Cancelar** ou **‹ Detalhe** descarta as mudanças. No protótipo, o cronograma aparece cortado no meio de uma parcela para indicar a rolagem; na implementação, a lista rola na região central da tela com o botão sempre visível. O cadastro rápido segue disponível no fluxo de Comprinhas.

### Gestão de cartões

- Na lista de cartões ativos, **+ Adicionar cartão** abre o formulário. Informar nome e titular, com final, limite, dia de fechamento e vencimento opcionais. Ao salvar, voltar à lista com o cartão cadastrado. **Cancelar** volta à lista.
- Em **Dados do cartão**, **Editar cartão** abre o formulário preenchido. Salvar volta à lista com os dados atualizados. Cancelar volta aos dados do cartão. Alterações nas datas de fechamento e vencimento preservam o cronograma das compras anteriores.
- **Arquivar cartão** pede confirmação. O cartão sai da lista de ativos e da seleção para novas compras. Compras, parcelas e faturas anteriores permanecem disponíveis. Ao arquivar o último cartão, mostrar **Nenhum cartão cadastrado** e o botão **+ Adicionar cartão**.
- O protótipo demonstra o cadastro de um terceiro cartão, a edição do nome do Cartão da família e o arquivamento dos dois cartões do cenário inicial. O cadastro rápido em Comprinhas e o formulário completo da lista são pontos de entrada para o mesmo cadastro no app.

## Transaction Registration with Card Support

### Updated Transaction Flow
```
User sends message: "Gastei R$ 100 no mercado"
     ↓
Parse message → amount: 100, category: "mercado"
     ↓
Ask user: "Forma de pagamento? [Dinheiro] [Débito/Pix] [Cartão de Crédito]"
     ↓
If "Cartão de Crédito":
    → Show: "Qual cartão? [Visa] [Mastercard] [Nubank] [Outros]"
    → Save transaction with: card_id, is_credit: true
     ↓
If "Débito/Pix":
    → Save transaction with: is_credit: false, card_id: null
     ↓
Send to backend: {amount_cents, category_id, payment_method, card_id, ...}
```

### Transaction Model Update

See the [MVP transaction model](../specs/stage-1-mvp-spec.md#data-models). A credit purchase stores the Family card ID, purchase amount and total interest in integer cents, the installment count and the member responsible for the expense.

## Payment Method Detection from Notification
#### Patterns to Detect Card Notifications
```
- "Compra de R$ 50,00 no Mercado X no seu cartão Visa"
- "Pagamento de R$ 120,00 no comércio Y - Mastercard"
- "Saque no crédito de R$ 200,00"
- "Fat do cartão: R$ 300,00"
- "Parcelamento de R$ 500,00 no cartão"
```

#### Detection Logic
```dart
({String? paymentMethod, int? cardId}) detectPaymentMethodAndCard(String texto) {
  // First check if it's credit card notification
  final isCredit = RegExp('cart\\.?ão|visa|mastercard|nubank|amex', caseSensitive: false)
      .hasMatch(texto);

  if (isCredit) {
    // Try to identify which card
    const cardIds = {'visa': 1, 'mastercard': 2, 'nubank': 3};
    for (final entry in cardIds.entries) {
      if (RegExp(entry.key, caseSensitive: false).hasMatch(texto)) {
        return (paymentMethod: 'credit', cardId: entry.value);
      }
    }
  }

  return (paymentMethod: 'debit', cardId: null);
}
```

#### Example Detections
```
Input: "Compra R$ 50 no mercado no cartão Visa"
→ isCredit: true, card_type: "visa"

Input: "Pagamento PIX R$ 30 no mercado"
→ isCredit: false, card_type: null

Input: "Fat cartão R$ 200"
→ isCredit: true, (card not identified, use default)
```

## Card Selection UI

### During Transaction Launch
After parsing message, show:
```
Forma de pagamento:
[ ] Débito/Pix
[ ] Cartão de Crédito (selecionar cartão)
```

If "Cartão de Crédito" selected:
```
Selecione o cartão:
[ ] Visa Platinum  [ ] Mastercard Gold
[ ] Nubank [ ] Outros
```

### After Transaction Saved
Show summary:
```
R$ 100,00 - Mercado
Pagamento: Cartão Visa (parcelamento em 2x)
Ou: Débito direto
```

## Reports & Analysis

### Per-Card Spending
- "Em quanto gastei no Visa este mês?"
- "Qual card tem maior limite utilizado?"
- "Média de gastos por card"

### Payment Summary
- Total debit/Pix vs credit
- Credit card total + minimum payments
- Due dates upcoming

### Backend Endpoints for Reports
```go
GET /relatorios/por-pagamento?periodo=mes
GET /cartoes/:id/relatorio?periodo=mes
```

## Privacy & Security
- **Never store full card number** - only last 4 digits (optional)
- **No CVV**, expiration dates stored
- **Encrypted storage** via flutter_secure_storage (Android Keystore)
- **Backend**: Only store masked data
- **Option to hide card details** in app settings

## Sync Between Devices
- Cards belong to the Family and sync to both devices. The optional cardholder is independent of the person responsible for the purchase.
- Transactions with card_id sync properly
- Archive cards with historical purchases to preserve the card and installment references.

## Design Flow

### First Launch
1. App prompts: "Vai usar cartão de crédito? Vamos cadastrar"
2. Or skip: "Não, só débito/Pix"
3. Later: Settings → "Meus Cartões" → "+ Adicionar"

### During Transaction (Chat)
```
User: "Gastei R$ 150 no restaurante"
App: "Forma de pagamento?"
   [Débito/Pix]     [Cartão de Crédito]
   
   (User taps Cartão)
   
   "Qual cartão?"
   [Visa] [Mastercard] [Nubank]
   
   (User selects Visa)
   
   ✓ Lançado: R$ 150,00 - Restaurante no Visa
```

### During Notification Detection
```
Notification: "Compra R$ 100 no Mercado X - Visa"
App detecta automaticamente:
→ "Reconheci uma compra de R$ 100,00 no Mercado X no cartão Visa.
   Deseja lançar automaticamente?"
   [Sim, lançar] [Não, editar] [Ignorar]
```

## MVP Scope
- ✅ Cadastrar cartões (nome, tipo/brand)
- ✅ Selecionar forma de pagamento ao lançar
- ✅ Detectar do texto da notificação se é crédito
- ✅ Guardar qual cartão na transação
- ✅ Limites de crédito e exibição
- ✅ Dia de fechamento/vencimento
- ✅ Parcelamento (parcelas, juros em centavos e faturas por mês). See the [installment rules](../specs/stage-1-mvp-spec.md#money-and-installment-rules).
- ✅ Fatura mensal view
- ✅ Integração com apps de banco que já categorizam

## API Changes Summary

### New Endpoints
```go
GET    /cartoes
POST   /cartoes
DELETE /cartoes/:id

# Updated transaction endpoint
POST   /transacoes  # now includes payment_method, card_id, is_credit
```

### Updated Transaction Model
```go
payment_method: enum("debit", "credit", "pix")
is_credit: boolean
card_id: integer (nullable)
```

## Visual Design Notes
- Cards displayed as chips with brand colors
- "Visa" = blue, "Mastercard" = red/black, "Nubank" = roxo
- Toggle switch for "Débito/Pix vs Crédito"
- When credit selected, show card selector below
- Tooltip/hover with last 4 digits if stored

## Integration with Other Features
- **Reports**: Filter transactions by card
- **Dashboard**: Show which card(s) used recently
- **Notifications**: Auto-detect and prompt
- **Salary**: Compare credit spending vs income
