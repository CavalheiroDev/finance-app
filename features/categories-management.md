# Feature: Categories Management

## Description
Manage the category system for transaction classification. Predefined categories editable by users.

## Default Categories (Initial Setup)
| Category | Icon | Typical Use |
|----------|------|-------------|
| Mercado | 🛒 | Supermercado, mercado |
| Restaurante | 🍽️ | Almoço, jantar, café |
| Transporte | 🚗 | Combustível, Uber, ônibus |
| Farmácia | 💊 | Remédios, produtos de saúde |
| Lazer | 🎬 | Cinema, shows, jogos |
| Salário/Rendimento | 💰 | Rendimento, freelance |
| Transferência | 🔄 | Transferências entre contas |
| Outros | 📦 | Categorias variadas |

## Category Edit Flow
1. **Settings → Categories** → List of all categories
2. **Tap to edit** → Change name and/or icon
3. **Swipe to delete** → Remove user category (defaults protected)
4. **Add new** → Create custom category

## Category Hierarchy (Optional)
```
Alimentação
├─ Mercado
├─ Restaurante
├─ Café
Beleza
├─ Cabeleireiro
├─ Maquiagem
```

## Backend Go Model
```go
type Category struct {
    ID        uint   `json:"id"`
    Name      string `json:"name"`
    Color     string `json:"color"` // Hex color code
    Icon      string `json:"icon"`  // Emoji or asset name
    OrganizationID uint `json:"organization_id"`
    CreatedAt time.Time
}
```

## API Endpoints
```go
GET /categorias         # List Family categories
POST /categorias        # Create new category
PUT /categorias/:id     # Update category
DELETE /categorias/:id  # Delete category (user-made only)
```

## Sync Between Devices (Husband/Wife)
- Categories synced via backend
- Default and custom categories belong to the Family.
- Concurrent edits follow the [shared sync protocol](device-sync.md#conflitos-e-compras-repetidas).

## Usage in Parsing
When message parsed, category mapped:
- "mercado" → Category ID 1
- "restaurante" → Category ID 2
- User types "gastos" → Suggest categories

## UI Design
- Grid of category chips in transaction screen
- Long-press to edit
- Search bar for finding categories
- Color preview squares next to names
