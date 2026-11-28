# Feature: Android Notifications Access

## Description
Read system notifications to detect finance-related purchases from bank/card apps and prompt user to register.

## Permission Required
- `android.permission.BIND_NOTIFICATION_LISTENER_SERVICE`
- User must enable permission in Android Settings → Notifications → App name

## Implementation

O app é escrito em Flutter, mas o `NotificationListenerService` não possui API Dart: ele será implementado como um plugin próprio, com o serviço nativo em Kotlin (abaixo) exposto ao Flutter via platform channel. O serviço apenas encaminha título, texto e pacote da notificação; a detecção e o processamento rodam em Dart.

### AndroidService (`NotificationListenerService`)
```kotlin
class FinançasNotificationService : NotificationListenerService() {
    override fun onNotificationPosted(sbn: StatusBarNotification?) {
        val extras = sbn!.notification.extras
        val titulo = extras.getString("android.title")
        val texto = extras.getString("android.text")
        val pacote = sbn.packageName
        
        // Process finance notifications
        processFinanceNotification(titulo, texto, pacote)
    }
}
```

## Notification Patterns to Detect
### Bank/Card Apps
- "Compra de R$ 50,00 no Mercado X"
- "Pagamento de R$ 120,00 no comércio Y"
- "Saque de R$ 200,00 em ATM"
- "Transferência de R$ 300,00"

### Format Detection
Regex patterns to identify transaction notifications:
- `R\\$\\s*([0-9.,]+)\\s+(compra|pagamento|transferência|saque)`
- Keywords: "compr", "pagament", "transfer", "saque"

## User Prompt Flow
1. Notification received → System intercepts
2. App detects finance pattern → Shows overlay/toast
3. User prompt: "Reconheci uma compra de R$ 50,00 no Mercado X. Adicionar às finanças?"
   - [ ] Sim, lançar
   - [ ] Não, ignorar
   - [ ] Lembre-me depois

## Privacy Considerations
- Only store detection metadata (not full notification text)
- No cloud transmission of raw notifications
- Option to disable notification reading in settings
- Clear indication when listening is active

## User Setup Flow
1. First app launch → Ask to enable notification permission
2. Open Settings → Direct link to Android notification permission page
3. Guide user to allow access for finance apps
4. Option to select which apps to monitor