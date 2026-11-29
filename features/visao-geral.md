# Finanças App - Visão Geral das Features

## App Personal de Finanças com Interface de Chat
**Público**: Apenas casal (usuário e esposa)
**Publicação**: Não será publicado em lojas
**Objetivo**: Registrar compras via chat + leitura de notificações

---

## Índice das Features

1. [Chat Interface](#1-chat-interface)
2. [Message Parsing](#2-message-parsing-nlp-para-finanças)
3. [Transaction Registration](#3-transaction-registration)
4. [Notification Access](#4-notification-access)
5. [Transaction History](#5-transaction-history)
6. [Categories Management](#6-categories-management)
7. [Reports & Dashboard](#7-reports--dashboard)
8. [Authentication & Security](#8-authentication--security)
9. [Device Sync](#9-device-sync-husband-wife)
10. [Backend API](#10-backend-api-go)
11. [Renda e holerite](#11-renda-e-holerite)
12. [Cartões e parcelas](#12-cartões-e-parcelas)

---

## 1. Chat Interface
**Arquivo**: `chat-interface.md`
- Interface principal baseada em conversa
- Usuário digita: "Gastei R$ 50 no mercado"
- Mensagens aparecem com bolhas (usuário vs sistema)
- Estados: Idle → Processing → Confirmation → Success/Error
- Botão de microphone para entrada de voz
- Quick actions baseados no contexto

## 2. Message Parsing
**Arquivo**: `message-parsing.md`
- Regex para extrair: valor, categoria, descrição
- Padrões suportados:
  - "Gastei R$ 50,00 no mercado"
  - "Paguei R$ 150 no restaurante"
  - "Gastei 85 reais no cinema"
- Fallback: se não entender, mostrar sugestões
- Extrair: amount, category, description, date

## 3. Transaction Registration
**Arquivo**: `transaction-registration.md`
- Fluxo: parse → confirmar → salvar → feedback
- Tela de confirmação: "Lançar R$ 50,00 - Mercado? [Sim] [Não]"
- Registro manual via botão "+"
- Categorias pré-definidas editáveis
- Suporte offline: salvar localmente se sem internet
- Endpoint Go: POST /transacoes

## 4. Notification Access
**Arquivo**: `notification-access.md`
- Permissão Android: `BIND_NOTIFICATION_LISTENER_SERVICE`
- Detectar notificações de apps de banco/cartão
- Padrões: "Compra de R$ 50,00 no Mercado X"
- Fluxo: notificação → detectar → perguntar usuário → lançar automaticamente ou sugerir
- Privacidade: apenas metadados, não texto completo

## 5. Transaction History
**Arquivo**: `transaction-history.md`
- Lista cronológica de transações
- Filtros: período, categoria, tipo
- Estatísticas resumidas no topo
- View por dia/mês/ano
- Gráficos de barras/pie
- Pull-to-refresh para sincronizar
- Swipe para editar/excluir

## 6. Categories Management
**Arquivo**: `categories-management.md`
- Categorias padrão: Mercado, Restaurante, Transporte, Farmácia, Lazer, Salário, Transferência, Outros
- Editar nome e ícone de categoria
- Categorias personalizadas do usuário
- Sincronizar entre dispositivos
- Mapping no parsing: "mercado" → categoria ID 1

## 7. Reports & Dashboard
**Arquivo**: `reports-dashboard.md`
- Cards resumo: total gasto, entrada, saldo, quantia
- Gráfico de barras: gasto por categoria
- Gráfico de linha: tendência temporal
- Gráfico de pizza: distribuição
- Períodos: hoje, este mês, 30 dias, 90 dias, este ano, personalizado
- Insights automáticos: "gastou 30% mais com transporte"
- Endpoints Go: /relatorios/resumo, /por-categoria, /tendencia

## 8. Authentication & Security
**Arquivo**: `authentication.md`
- Contas individuais vinculadas à mesma Família por convite
- Biometria ou credencial do aparelho para desbloqueio local
- Nenhum login externo/Google/Facebook
- Dados armazenados localmente/encryptados
- "Esqueci a senha" = resetar dados locais
- 3 tentativas + lock 30s

## 9. Device Sync
**Arquivo**: `device-sync.md`
- Ambos os dispositivos sincronizam com mesmo backend Go
- Fila offline, reenvio sem duplicatas, cursor de mudanças e revisão de conflitos
- Indicadores de sync: ícone + toast "Sincronizado com sucesso"
- Setup: código de pareamento entre dispositivos
- Apenas transações, categorias, rendas e cartões sincronizam. Credenciais ficam fora da sincronização

## 10. Backend API
**Arquivo**: `api-backend.md`
- Go + Gin + SQLite
- Endpoints: auth, transações, categorias, relatórios, sync
- Docker para desenvolvimento
- Validação de entrada, tratamento de erros
- Migrações SQL versionadas
- Segurança: rate limiting, CORS, auth simples

---

## 11. Renda e holerite

- [Cadastro de renda](salary-management.md) com valor e periodicidade para calcular saldo e projeções.
- Importação de holerite em PDF com confirmação do valor detectado.

## 12. Cartões e parcelas

- [Cadastro de cartões](card-management.md) com limite, fechamento e vencimento.
- Identificação do cartão no lançamento, compras à vista ou parceladas, juros e valor em aberto.
- Gastos por cartão e consulta à fatura mensal.

## Início e navegação

- Após entrar ou aceitar um convite, abrir **Início**. Mostrar o nome da pessoa autenticada e o ícone de perfil no canto superior direito. O cabeçalho mostra o ícone de menu no canto superior esquerdo, com o título **Início** ao lado.
- Na seção **Famílias**, mostrar o nome cadastrado da família atual, como **Casa**, em 26 sp, negrito e alinhado à esquerda. A ação **Ver família** abre seus detalhes. O título da seção dá o contexto para o nome.
- Mostrar até três **Últimas comprinhas** sobre uma superfície com fundo próprio, da mais recente para a mais antiga, com descrição, forma de pagamento e valor. Identificar o cartão usado nas compras no crédito. A seta à direita indica que tocar na linha abre o detalhe da comprinha. Para compras parceladas, mostrar o valor da parcela do mês e sua posição no parcelamento, como **Parcela 1 de 2**. Quando estiver vazia, mostrar o estado vazio. **Ver comprinhas** abre a lista completa de compras e despesas.
- O menu lateral está disponível em **Início**, **Família** e **Comprinhas**. Oferece acesso a essas telas, a **Cartões**, **Faturas** e **+ Nova comprinha**. **Cartões** e **Faturas** abrem a lista de cartões, onde é possível escolher qual fatura consultar. Em todas essas telas, o nome da tela fica ao lado do ícone, no mesmo cabeçalho. Com o painel aberto, o ícone continua no mesmo lugar, em destaque, com o rótulo **Fechar menu** ao lado. Tocar no ícone ou no rótulo retorna à tela de origem.

## Escopo da primeira versão (MVP)

[Plano de desenvolvimento e ponto de retomada](../PLANO-DESENVOLVIMENTO.md)

O MVP reúne todas as funcionalidades definidas para o app. Cada pessoa entra com sua conta e pode alternar entre sua visão, a do outro membro e o total da Família. Valores são armazenados e sincronizados em centavos. As três specs abaixo descrevem a mesma versão de lançamento.

- [Chat, transações e renda](../specs/stage-1-mvp-spec.md) inclui entrada por texto e voz, histórico, categorias, renda manual, importação de holerite em PDF e parcelas.
- [Sincronização e notificações](../specs/stage-2-sync-notifications-spec.md) inclui uso offline, troca de dados entre os celulares e sugestões de lançamento a partir de notificações.
- [Relatórios e cartões](../specs/stage-3-reports-cards-spec.md) inclui painel, gráficos, cartões, fatura mensal e exportação de dados.

---

## Temas do app

O modo claro usa **verde pinho** e o modo escuro usa **índigo**. No menu lateral, **Aparência** oferece **Sistema**, **Claro** e **Escuro**. A escolha se aplica imediatamente e é preservada ao reabrir o app. **Sistema** acompanha o tema do Android. As telas e estados pendentes estão no [plano de design do MVP](../PLANO-DESENVOLVIMENTO.md#telas-do-mvp-no-penpot).

| Papel | Claro | Escuro |
| --- | --- | --- |
| Fundo | `#F7FAF7` | `#171828` |
| Texto principal | `#19251E` | `#EAEBFA` |
| Ação principal | `#245B43` | `#BFC3FF` |
| Texto sobre a ação principal | `#FFFFFF` | `#252859` |

Use a cor de ação em botões e navegação. No histórico, identifique entradas e saídas com rótulo e sinal (`+` ou `−`). Mantenha tipografia, componentes e espaçamentos consistentes entre os temas.

## Tecnologias Definidas
- **Frontend**: Flutter (Dart) com Riverpod — Android only, sem publicação em lojas
- **Backend**: Go (Gin + SQLite)
- **Banco**: SQLite (backend) + Drift (local no app)
- **Autenticação**: Contas individuais e sessão por conta (token no flutter_secure_storage)
- **Sync**: Backend central entre dispositivos, fila persistente no Drift e workmanager em segundo plano

### Versões do app (conferidas no pub.dev em 28/11/2026)

Pacote estável mais recente no momento da definição. Sempre resolva as versões com `flutter pub add` ao criar ou atualizar o projeto, para pegar o estável mais recente.

| Papel | Pacote | Versão |
| --- | --- | --- |
| SDK | Flutter (Dart 3.14) | 3.50.1 stable |
| Estado e injeção | flutter_riverpod | 3.5.0 |
| Banco local | drift + drift_flutter | 2.35.4 / 0.3.1 |
| SQLite nativo | sqlite3 | 3.9.2 |
| HTTP | dio | 5.11.1 |
| Navegação | go_router | 18.1.4 |
| Background | workmanager | 0.10.10 |
| Token seguro | flutter_secure_storage | 11.2.0 |
| Gráficos | fl_chart | 1.3.2 |
| Voz | speech_to_text | 7.5.0 |
| Moeda e datas pt-BR | intl | 0.20.3 |
| Lint / testes | flutter_lints / mocktail | 6.0.0 / 1.0.5 |

Notificações do sistema: plugin próprio em Kotlin via platform channel (`NotificationListenerService`). O pacote `sqlite3_flutter_libs` está obsoleto e não faz parte do setup — o `sqlite3` 3.x embute o binário nativo.

## Contato/Próximas Decisões
- Definir linguagem de preferência confirmada: Go backend + Flutter ✓ (anteriormente Kotlin Android; migrado em 28/11/2026)
- Definir se usará notificações do sistema (opcional, depende de permissão do usuário)
