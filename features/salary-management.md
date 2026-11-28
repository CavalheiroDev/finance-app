# Feature: Salary Management

## Description
Allows users to set and manage their monthly salary. This is used for financial calculations, reports, and tracking income vs expenses.

## Manual Salary Entry (MVP)

### Salary Setup Screen
- **First launch**: Prompt to set monthly salary
- **Access later**: Settings → "Renda Mensal" → Edit salary
- **Input**: R$ amount with keyboard
- **Period selector**: Monthly (default), Bi-weekly, Weekly, Custom

### Salary Data Structure
```json
{
  "id": 1,
  "organization_id": 1,
  "user_id": 1,
  "amount_cents": 500000,
  "period": "monthly",  // monthly, bi_weekly, weekly, custom
  "custom_days": 15,    // if custom period
  "created_at": "2024-01-15T10:00:00",
  "updated_at": "2024-01-15T10:00:00"
}
```

### UI Components
- **SalaryCard**: Display current salary at top of dashboard
- **EditButton**: Opens salary picker
- **PeriodTabs**: Monthly | Bi-weekly | Weekly | Custom
- **AmountInput**: Number field with R$ prefix
- **Save Button**: Saves and returns

### Validation
- Amount must be > 0
- Maximum reasonable amount (optional: R$ 1,000,000)
- Period must be selected
- Show "Salário não definido" if none set

### Usage in App
- **Dashboard**: Show "Salário: R$ 5.000,00" card
- **Reports**: Filter income transactions by salary period
- **Balance Calculation**: Total income - Total expenses = Saldo líquido
- **Monthly Projections**: Based on salary + expected expenses

## API Endpoints (Go Backend)

### Save Salary
```go
POST /salario
{
  "amount_cents": 500000,
  "period": "monthly"
}
```
**Response:** `{"status": "ok", "salary_id": 1}`

### Get Salary
```go
GET /salario
```
**Response:** `{"amount_cents": 500000, "period": "monthly"}`

## Local Storage (Android Room)
- Single salary record per user
- Persists across app restarts
- Syncs with backend when online

## PDF Holerite Reading (MVP)

- **Goal**: Automatically extract salary from PDF pay stubs
- **Challenge**: PDF format varies by employer
- **Solution**: 
  - Use PDF text extraction library
  - Regex patterns for "Salário", "Renda", "Pay", etc.
  - Allow user to select which PDF to import
  - Map detected values to salary fields

### Potential PDF Patterns
```
- "Salário: R$ 3.500,00"
- "Renda Mensal: R$ 4.200,00"
- "Pay: $ 2,500.00"
- "Gross Pay: $ 5,000"
- "Monthly Income: R$ 6,000.00"
```

### Import Flow
1. Add PDF picker intent
2. Extract text from first few pages
3. Search for salary-related keywords
4. Parse numeric value (handle R$, ., , formatting)
5. Prompt: "Encontrei R$ 3.500,00 no holerite. Confirmar como salário?"
6. Save if user confirms

## UI Design Notes
- Prominent display on dashboard
- Easy edit access from settings
- Visual cue: "Salário não definido" if not set
- Period selector with icons
- Maybe show "13º salário" as optional extra field

## Backend Go Model
```go
type Salary struct {
    ID             uint  `json:"id"`
    OrganizationID uint  `json:"organization_id"`
    UserID         uint  `json:"user_id"`
    AmountCents    int64 `json:"amount_cents"`
    Period    string  `json:"period"` // "monthly", "bi_weekly", "weekly"
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

## API Routes
```go
GET    /salario              # Get current user salary
POST   /salario              # Save/update salary
DELETE /salario              # Reset/remove salary (optional)
```

## Sync Between Devices
- Same as other data: sync via backend
- Each member can edit their own salary. Both salaries sync and are visible to both members.
- The Family total sums the two members’ monthly income. Filter by member to see the individual amounts. Round period conversions to the nearest cent before summing.

## Calculations Using Salary

### Monthly Income (if period = monthly)
- Just: `amount`

### Bi-weekly to Monthly
- `amount * 2.17` (approximately 52 weeks / 12 months)

### Weekly to Monthly
- `amount * 4.33`

### Custom Period
- User specifies days per period
- App calculates monthly equivalent

### Example: Net Monthly Position
```
Salário Mensal:     R$ 5.000,00
Total Gastos Mês:   R$ 3.200,00
Saldo Líquido:      R$ 1.800,00
```

## Design Flow
1. **First launch** → Show salary setup screen (modal or separate page)
2. **User enters** R$ 3.000,00 → Monthly period saved
3. **Dashboard shows** "R$ 3.000,00 - Sua renda"
4. **Edit** → Settings → "Renda Mensal" → Update value
5. **Delete** → "Remover salário" → Dashboard shows "Não definido"

## Priority
- **MVP**: Manual salary entry and PDF payslip import with confirmation
- **Optional**: Multiple income sources

## Integration with Other Features
- **Reports**: Filter by income source = salary
- **Transactions**: Compare expenses vs salary
- **History**: Track salary changes over time
- **Dashboard**: Salary card component
