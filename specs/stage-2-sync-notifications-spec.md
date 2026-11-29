# MVP Specification: Sync & Notifications

> **Escopo da entrega.** A sincronização básica entre aparelhos pertence ao MVP. Notificações bancárias, preferências avançadas e a tela de revisão de conflitos ficam na fase 2. Consulte o [plano de desenvolvimento](../PLANO-DESENVOLVIMENTO.md).

## Objective
Define device synchronization and Android notification detection for the [first release](stage-1-mvp-spec.md).

## Core Features

### 1. Device Sync

Both accounts connect to the same Go API and share Family records. Each device writes first to Drift and uses the workmanager package to send its persistent queue to the SQLite-backed server. The app uses server cursors to receive changes and versions to detect conflicts. See the [sync feature](../features/device-sync.md) for the protocol and queue behavior.

### 5. Android Notification Reading
- [x] Service: `NotificationListenerService`
- [x] Permission: User must enable in Settings → Notifications → Finanças
- [x] Detect finance-related notifications
- [x] Patterns to detect:
  - "Compra de R$ 50,00 no Mercado X no seu cartão Visa"
  - "Pagamento de R$ 120,00 no comércio Y - Mastercard"
  - "Saque no crédito de R$ 200,00"
  - "Fat do cartão: R$ 300,00"
  - "Transferência de R$ 300,00 entre contas"

### 6. Detection Logic (Dart)

The native service (a Kotlin plugin exposed to the app via platform channel) only forwards the title, text and package to Dart. The detection itself runs in Dart:

```dart
class FinancasNotificationService {
  // Recebido do plugin nativo via platform channel.
  void onNotificationPosted(String titulo, String texto, String pacote) {
    final (paymentMethod, cardId) = detectPaymentAndCard(texto);

    if (paymentMethod != null) {
      // Show prompt to user
      promptTransaction(
        amountCents: extractAmountCents(texto),
        category: detectCategory(texto),
        description: extractMerchant(texto),
        paymentMethod: paymentMethod,
        cardId: cardId,
        source: 'notification_$pacote',
      );
    }
  }

  (String?, int?) detectPaymentAndCard(String texto) {
    final lower = texto.toLowerCase();

    // Check if credit card
    final isCredit =
        RegExp('visa|mastercard|nubank|cart\\.?ão').hasMatch(lower);

    int? cardId;

    if (isCredit) {
      // Try to identify which card
      if (RegExp('visa').hasMatch(lower)) {
        cardId = 1; // Visa ID
      } else if (RegExp('mastercard').hasMatch(lower)) {
        cardId = 2; // Mastercard ID
      } else if (RegExp('nubank').hasMatch(lower)) {
        cardId = 3; // Nubank ID
      }
    }

    return (isCredit ? 'credit' : 'debit', cardId);
  }
}
```

### 7. User Prompt Flow (from Notification)
```
Notification received → System intercepts
→ App detects: "Compra R$ 50,00 no Mercado X - Visa"
→ Show overlay/toast: "Reconheci uma compra de R$ 50,00 no Mercado X no cartão Visa.
   Deseja lançar automaticamente?"
   [ ] Sim, lançar agora
   [ ] Não, editar valores
   [ ] Ignorar esta notificação
   [ ] Não perguntar mais sobre esse tipo

   (If user taps "Sim"):
   → Save transaction with: is_credit=true, card_id=Visa
   → Show: "✓ Lançado no chat"
   → Sync with backend
```

### 8. Privacy Considerations
- [x] Never transmit raw notification text to backend
- [x] Only send extracted and confirmed fields, including amount_cents, merchant, category, payment_method and card_id
- [x] User can disable notification reading in settings
- [x] Clear indication when listening is active (icon in status bar)
- [x] Option to clear notification history from app settings

### 9. Conflict Resolution

Use record versions to detect concurrent edits and ask the member to resolve them. Retry an operation using the same ID and use a separate confirmation for possible duplicate purchases. See [conflicts and repeated purchases](../features/device-sync.md#conflitos-e-compras-repetidas).

### 10. UI Updates
#### Sync Indicator
- Header: ↔️ icon + text
- Color: Green = synced, Yellow = syncing, Red = error
- Toast: "Sincronização concluída" / "Falha na sincronização"

#### Notification Permission Screen
- First launch → Ask: "Quer permitir que o app leia notificações de banco/cartão?"
- Settings → "Permissões" → "Leitura de notificações" → Toggle
- Direct link to Android: Settings → Apps → Finanças → Permissões → Notificações

### 11. Backend Sync Endpoints

- `GET /sync?cursor=<cursor>` pulls paginated Family changes including deletions.
- `POST /sync` accepts queued operations with stable IDs and base versions.
- Both endpoints require an individual session, verify Family membership and apply rate limits.

### 12. Persistence

Keep record versions, operation results and the Family change log in SQLite. Keep the outbox and cursor in Drift.

### 13. Acceptance Criteria
- [ ] Both devices sync transactions after creating one on other
- [ ] Sync works over 3G/4G/WiFi (WiFi preferred large data)
- [ ] Notification permission requested and granted
- [ ] Finance notifications detected and prompt shown
- [ ] Tapping "Sim" from notification saves transaction
- [ ] Sync indicator shows correct status
- [ ] Manual "Sincronizar agora" works
- [ ] Concurrent edits surface a conflict, retries do not duplicate purchases and deletions reach the other device

## Technical Requirements
- **Backend**: Shared Go backend with two sync endpoints
- **Frontend**: Flutter + NotificationListenerService via platform channel (native plugin in Kotlin)
- **Database**: Persist Family change events and processed operations
- **Android**: minSdk 21+ (Flutter default), compatibility mode
- **Testing**: Test sync on 2 real devices (or emulators)

## Implementation Tasks
1. Add sync endpoints to Go backend (/sync GET/POST)
2. Create SQLite tables for the change log and processed operations
3. Implement the notification-reading plugin: a Kotlin `NotificationListenerService` exposed to Flutter via platform channel
4. Add permission request flow (first launch)
5. Implement detection regex patterns
6. Create user prompt UI (confirmation overlay)
7. Test sync between 2 emulators/devices
8. Polish UI and error handling
