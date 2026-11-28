# Feature: Message Parsing (NLP for Finance)

## Description
Parse user messages to extract transaction data: amount, category, description, and date. Uses regex patterns and optional NLP processing.

## Supported Message Patterns
- "Gastei R$ 50,00 no mercado"
- "Paguei R$ 150 no restaurante"
- "Gastei 85 reais no cinema"
- "Compra no supermercado: R$ 120,50"
- "Transferi R$ 200 para esposa"
- "Recebi R$ 500 de salário"

## Parsing Logic
1. **Amount extraction**: Regex to find R$ values, "reais", "R$", numbers. Convert the matched Brazilian notation directly to integer cents.
   - Pattern: `R\\?\\$?\\s*([0-9]+[.,]?[0-9]*)`
   
2. **Category detection**: Keyword matching
   - Mercado/supermercado → "mercado"
   - Restaurante/comida → "restaurante" 
   - Transporte/Combustível → "transporte"
   - Farmácia → "farmácia"
   - Compras/Loja → "compras"
   - Salário/Rendimento → "renda/entrada"

3. **Description**: Full original message as fallback

4. **Date**: Use current date/time if not specified

## Example Parsing Output
```json
{
  "amount_cents": 5000,
  "category": "mercado", 
  "description": "Gastei R$ 50,00 no mercado",
  "date": "2024-01-15T14:30:00"
}
```

## Fallback Behavior
If parsing fails:
- Show "Não entendi, tente: 'Gastei R$ 50 no mercado'"
- Offer quick categories buttons
- Allow manual editing before saving

## Tech Stack
- Kotlin regex or Python if using model
- Simple pattern matching, with optional ML
- Case insensitive matching
