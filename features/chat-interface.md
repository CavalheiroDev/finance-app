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

## Protótipo do MVP

- **Chat** no menu lateral abre a conversa, com entrada por texto, **Gravar áudio** e atalho para **+ Nova comprinha manual**.
- Texto e voz chegam ao mesmo rascunho, com valor, descrição, categoria padrão, data e forma de pagamento. Perguntar pelos dados obrigatórios que faltarem. Exigir confirmação antes de salvar e permitir editar ou cancelar a sugestão. A conta autenticada é a responsável pela compra.
- **Editar dados** abre um pop-up que sobe da parte inferior, sobre a revisão do Chat. O formulário vem preenchido com descrição, valor, categoria, data e forma de pagamento. **Revisar alterações** volta à confirmação com os dados corrigidos. **Cancelar** fecha o pop-up e descarta as alterações ainda não revisadas. No Penpot, tocar em **Descrição** demonstra a troca de **Mercado** para **Mercado da semana**.
- Após confirmar, gravar localmente, mostrar o estado real da sincronização e oferecer **Abrir comprinhas** ou **Nova mensagem**. A lista exibe a compra salva.
- No Penpot, texto e voz usam o exemplo **Gastei R$ 50 no mercado no Pix**. A gravação e a edição são demonstradas com dados estáticos. O tratamento de dados incompletos, falhas e permissões de microfone fica especificado para a implementação.
