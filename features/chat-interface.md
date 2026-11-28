# Feature: Chat Interface

## Description
The main user interface is a chat-based conversation where users can simply type or speak messages like "Gastei R$ 50 no mercado" and the app will register the transaction. The chat is the primary interaction model.

## Components
- **ChatContainer**: Scrollable message area displaying both user messages and system responses
- **InputField**: Text input with send button + voice input option
- **MessageBubble**: Individual message display (user vs system)
- **QuickActions**: Suggested responses/buttons based on message context (e.g., after detecting "R$ 50", show "Confirm R$ 50" button)

## Message Flow
1. User types/sends message
2. App immediately displays user message
3. App processes message (parse for transaction data)
4. System responds with confirmation or ask for clarification
5. If confirmed, transaction is saved and system acknowledges

## UI States
- **Idle**: Empty chat or welcome message
- **Processing**: "Analisando..." while parsing message
- **Confirmation**: Show what was detected before saving
- **Success**: "✓ Lançado!" confirmation
- **Error**: "Não entendi, tente novamente"

## Design Notes
- Large touch targets for send button
- Voice input microphone button prominent
- Dark mode friendly colors
- Accessible text size