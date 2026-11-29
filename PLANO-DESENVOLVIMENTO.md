# Plano de desenvolvimento do app de finanças

O objetivo é instalar e usar a primeira versão do app nos dois celulares. As iterações abaixo organizam o MVP e deixam as ampliações para a fase 2. A mesma iteração pode ocupar mais de uma sessão, conforme o tamanho das tarefas e o que for possível verificar.

O escopo está na [visão geral das funcionalidades](features/visao-geral.md) e nas specs de [transações e renda](specs/stage-1-mvp-spec.md), [sincronização e notificações](specs/stage-2-sync-notifications-spec.md) e [relatórios e cartões](specs/stage-3-reports-cards-spec.md).

## Ponto de retomada

- **Já definido.** App Android em Flutter (Dart) com Riverpod e Drift, API Go com Gin e SQLite, contas individuais na mesma Família, valores em centavos e sincronização com fila persistente, cursor e revisão de conflitos. A leitura de notificações usa um plugin próprio em Kotlin via platform channel sobre o `NotificationListenerService`.
- **Estado atual.** A [base da API Go](api/README.md) foi validada com Go 1.27.4. A [base do app Flutter](mobile/README.md) foi criada na pasta `mobile/` com Riverpod, Drift e tela de histórico com estado vazio, validada por testes de persistência e de tela. O ambiente local usa Flutter 3.50.1 stable, JDK Temurin 21 e Android SDK Platform 36.
- **Próxima sessão.** Iniciar a iteração de Contas e Família pelo cadastro, login e criação da Família na API.

## Telas do MVP no Penpot

Os desenhos estão no arquivo [Finanças — Contas e Família](https://design.penpot.app/#/workspace?file-id=7d3e61e0-34c6-81f6-8009-04275db4a6d0&page-id=b417b15d-570e-80c0-8009-04274bca0d64). Para testar a navegação, abra o modo de apresentação e selecione **Cadastrar primeira comprinha** ou **Cadastrar outra comprinha**.

Em tema claro, já estão desenhados o acesso e cadastro de conta, a criação e entrada na Família, membros e convite, Início, menu lateral e o cadastro de Comprinhas com Pix, débito ou crédito. O protótipo inclui a seleção e o cadastro rápido de cartão, a escolha de parcelas, a confirmação e o retorno à lista com a parcela do mês.

### Pendências de design

- [x] **Comprinhas.** Desenhar detalhe com total e cronograma de parcelas, edição e confirmação de exclusão. Conferidos no Penpot os links da lista e de Início, as voltas após salvar ou excluir e o cancelamento. A edição também demonstra a troca de cartão de crédito para Pix ou débito, e a alteração de duas parcelas para uma. Os links até a lista e o detalhe atualizados foram conferidos no Penpot.
- [x] **Comprinhas.** Desenhar os filtros por pessoa e mês. Conferidos no Penpot os caminhos de aplicação por pessoa e mês, a combinação sem resultados e a limpeza dos filtros. **Mês** e **Pessoa** abrem seletores em lista. O mês aparece no formato MM/AAAA. A tela também filtra por forma de pagamento e cartão. As listagens de Comprinhas e o resumo de Início mostram como cada compra foi paga e usam uma seta para indicar que a linha abre o detalhe.
- [x] **Comprinhas.** Validar o fluxo principal em tema claro. Mercado cobre edição e exclusão, e Farmácia e Padaria ilustram o detalhe de pagamentos únicos.
- [x] **Cartões e faturas.** Desenhar a lista, os dados do cartão, a fatura mensal e o pagamento. O protótipo conecta a parcela ao detalhe da comprinha e demonstra a fatura paga. O exemplo do Cartão pessoal inclui 12 parcelas, cronograma completo e atualização de seis para sete parcelas pagas.
- [x] **Comprinhas parceladas.** Edição limitada a descrição e categoria quando já houver parcela paga, desenhada no detalhe do exemplo em 12 parcelas. A tela de edição resume o pagamento apenas para leitura, o cronograma aparece cortado indicando a rolagem com o botão sempre visível, e salvar demonstra a descrição corrigida com a confirmação **Alterações salvas** no detalhe. Estrutura, posições e interações conferidas pelo MCP no Penpot. A prévia exportada foi conferida após reconstruir os rótulos e o quadro único de pagamento.
- [x] **Gestão de cartões.** Cadastro pela lista, edição, confirmação de arquivamento e estado sem cartões desenhados no Penpot. Tocar em um cartão abre os dados; **Faturas** fica dentro de cada cartão e abre a fatura correspondente.
- [x] **Faturas.** Consulta a outubro, novembro e dezembro de 2026 e acesso às faturas de cartões arquivados no Penpot. O cabeçalho mostra o mês e o ano selecionados. Um único gráfico de barras com linha de base comum mostra o total por mês e permite demonstrar a troca por toque. A rolagem horizontal fica especificada para o Flutter. O protótipo demonstra meses sem lançamentos e a lista de arquivados vazia ou preenchida.
- [x] **Chat.** Protótipo com entrada por texto e demonstração de voz, revisão, edição da sugestão, confirmação e retorno a Comprinhas. A entrada manual continua acessível. A edição abre um pop-up inferior com o formulário preenchido e volta à confirmação antes de salvar. A prévia exportada do formulário foi conferida.

**Próxima sessão.** Validar o protótipo do MVP e retomar a implementação de Contas e Família.

### Design da fase 2

- [ ] **Ajustar parcelas em aberto.** Desenhar a renegociação do saldo restante como fluxo separado, preservando parcelas e faturas já pagas. A regra está na especificação de Comprinhas.
- [ ] **Renda.** Desenhar renda por pessoa e consolidada da Família, cadastro e edição de renda recorrente, seleção do holerite em PDF e revisão dos dados extraídos.
- [ ] **Notificações bancárias.** Desenhar pedido de permissão, escolha dos apps monitorados e revisão da compra detectada com ações para confirmar, editar ou ignorar.
- [ ] **Painel e relatórios.** Desenhar resumo mensal de entradas, saídas e saldo, gastos por categoria e cartão, tendências e projeções, com filtros por pessoa e período.
- [ ] **Configurações e dados.** Desenhar desbloqueio local, status e preferências de sincronização, sincronização manual, resolução de conflitos, exportação CSV e JSON, modo demonstração, limpeza de dados e exclusão de conta.
- [ ] **Aparência.** Desenhar o acesso pelo menu lateral e o seletor **Sistema**, **Claro** e **Escuro**. Aplicar o índigo aprovado a todas as telas e estados do tema escuro, incluindo campos, listas vazias, seletores, diálogos e confirmações.
- [ ] **Categorias personalizadas.** Criar, editar, excluir e mesclar categorias.

## Iterações até a primeira versão

### 1. Base executável

- [x] Criar a API Go/Gin, configuração local, migrações SQLite versionadas e endpoint de saúde.
- [x] Criar o app Flutter com Riverpod, configurar o Drift e documentar como compilar e executar os dois projetos.
- **Validar.** A API inicia com um SQLite vazio e o app abre em um emulador ou celular. A migração pode ser executada novamente sobre o mesmo banco sem reaplicar alterações. No app, um lançamento gravado é recuperado após fechar e reabrir o banco local.
- **Validação do app.** O `flutter analyze` passou sem issues e os cinco testes passaram: os três de persistência confirmam que um lançamento é recuperado após fechar e reabrir o banco, que o histórico ordena do mais recente para o mais antigo e que regravar a mesma transação não duplica o registro; os dois de tela confirmam o estado vazio e a exibição de um lançamento com valor em reais. O APK de debug foi compilado com JDK 21, instalado e aberto no emulador Android 36 (Pixel 7): o app ficou em primeiro plano, criou o banco local pelo Drift e não registrou erros no logcat.

### 2. Contas e Família

- **Design da Família.** O convite aparece acima da lista. O protótipo demonstra a remoção de outro membro com confirmação e retorno à lista atualizada.

- [ ] Implementar cadastro, login, criação de Família, convite de uso único, e restauração da sessão.
- [ ] Exibir os membros da Família e aplicar a verificação de acesso no backend.
- **Validar.** Duas contas distintas entram na mesma Família e um convite usado não pode ser reutilizado. Uma conta fora da Família não consegue ler seus dados.

### 3. Primeiro lançamento offline

- **Design da navegação.** [Início e menu lateral](features/visao-geral.md#início-e-navegação) conectados ao fluxo de Comprinhas no Penpot. O cabeçalho foi padronizado em Início, Família e Comprinhas, com o título ao lado do ícone de menu à esquerda. O mesmo ícone fecha o painel. O atalho **Faturas**, ao lado de **Cartões**, abre a lista de cartões.

- **Design.** [Comprinhas](features/transaction-registration.md#telas-de-comprinhas) atualizado no Penpot. Os links do protótipo foram conferidos da lista até a confirmação e o retorno. O próximo passo é implementar o formulário com pagamento na própria tela, atribuição à conta autenticada e confirmação local no Flutter. O protótipo mostra cartão e parcelas apenas no crédito, com atalho para cadastrar um cartão. Conferidos os caminhos de Pix, débito, crédito à vista e parcelado, incluindo cadastro de cartão e retorno à lista. O arquivo do Penpot foi reorganizado com o fluxo principal em uma linha, seletores e variações abaixo. Os quadros substituídos e sem referências foram removidos. A confirmação mostra o total e o resumo do parcelamento, e as listagens mostram o valor e o número da parcela do mês. O Penpot demonstra a primeira parcela e o pagamento único. Conferidos os links após a reorganização e a ausência de sobreposição entre os quadros.

- [ ] Implementar a gravação local da transação e da operação pendente na mesma transação do Drift. Usar UUIDs, centavos e campos distintos para autor e responsável.
- [ ] Entregar cadastro manual, categorias padrão, histórico, edição e exclusão, com filtros por pessoa e período.
- **Validar.** Em modo avião, registrar uma despesa atribuída à conta autenticada, fechar e reabrir o app e conferir os dados no histórico.

### 4. Sincronização entre os dois aparelhos

- [ ] Entregar envio da fila e leitura paginada por cursor, reenvio idempotente, exclusões e indicação de status. Integrar o pacote workmanager. A revisão de conflitos, a sincronização manual e a preferência de Wi-Fi ficam na fase 2.
- [ ] Sincronizar primeiro transações e ampliar o mesmo fluxo para cartões e faturas conforme forem implementados.
- **Validar.** Um lançamento viaja de um aparelho ao outro. Reenviar a operação não duplica o gasto. Uma exclusão se propaga e duas edições offline concorrentes têm resultado consistente entre os aparelhos.

### 5. Chat

- [ ] Converter frases em rascunhos com valor, data, categoria e forma de pagamento quando reconhecidos. Oferecer confirmação, edição, sugestões e alternativa manual.
- [ ] Integrar entrada por voz ao mesmo fluxo. Usar as categorias padrão no MVP.
- **Validar.** Texto e voz chegam à mesma confirmação. Uma frase incompleta pode ser corrigida e a confirmação gera um único lançamento. Validar a entrada por voz no Android e documentar quando a opção estiver indisponível.

### 6. Cartões e parcelas

- [ ] Entregar cadastro e arquivamento de cartões, titular, limite, fechamento e vencimento. Integrar a escolha e o cadastro de cartão ao lançamento manual e manter o tratamento de juros conforme as regras do chat e do parcelamento.
- [ ] Calcular o cronograma de parcelas, fatura do mês, saldo em aberto e baixa da fatura sem duplicar a despesa.
- **Validar.** Testar compras à vista e parceladas, com e sem juros, incluindo virada da fatura, mês curto e rateio de centavos.

### 7. Instalação e validação do MVP

- [ ] Configurar API com HTTPS, volume persistente do SQLite, backup e restauração. Gerar o APK para instalação privada.
- [ ] Fazer o teste de ponta a ponta nos dois celulares. Cobrir convite, registro offline, sincronização, chat, parcelas e faturas.
- **Validar.** Os dois conseguem usar o app no dia a dia. Restaurar um backup em ambiente separado e conferir os registros. Revisar os critérios do escopo inicial antes de considerar o MVP entregue.

## Iterações da fase 2

- [ ] Implementar renda recorrente, importação de holerite, categorias personalizadas, renegociação de parcelas, preferências de sincronização e resolução de conflitos.
- [ ] Implementar desbloqueio local, seletor de aparência e tema escuro.

### Notificações financeiras

- [ ] Implementar pedido de permissão, seleção de apps e leitura local. Transformar a notificação detectada em rascunho para confirmar, editar ou ignorar.
- [ ] Testar os formatos de notificação dos bancos e cartões que o casal usa.
- **Validar.** Uma compra reconhecida só vira lançamento após confirmação. Desativar o recurso interrompe as sugestões. O texto original não entra na fila de sincronização.

### Painel, relatórios e gestão de dados

- [ ] Exibir entradas, saídas, saldo, tendências, gastos por categoria, projeções e visão por cartão. Integrar filtros por pessoa e período, detalhamento de transações e tema escuro.
- [ ] Entregar exportação CSV e JSON, modo com dados fictícios e fluxos de limpeza de dados e exclusão de conta conforme as specs.
- **Validar.** Os cartões de resumo, gráficos e exportações batem com uma amostra conhecida de transações e parcelas. O painel continua consultável offline e os totais coincidem nos dois celulares após sincronizar.

## Registro entre sessões

No início de cada sessão, ler o ponto de retomada e escolher uma tarefa pendente com um resultado verificável. Ao terminar, marcar apenas os itens concluídos, registrar o teste feito e atualizar a próxima ação. Se uma decisão mudar o comportamento do app, atualizar também a spec correspondente.

| Sessão | Entrega ou decisão | Verificação | Próxima ação |
| --- | --- | --- | --- |
| Planejamento | Escopo do MVP, arquitetura e ordem de implementação definidos | Plano conferido com as três specs | Criar e validar a base da API Go com SQLite |
| Base da API | Rota de saúde, configuração e primeira migração SQLite implementadas | Build e testes passaram. Duas inicializações retornaram HTTP 200 e deixaram uma única migração registrada | Criar e validar o projeto Android mínimo |
| Fluxo de desenvolvimento | [Regras gerais](AGENTS.md) para branches, PRs para a main e documentação por entrega | Referências ao plano e às regras da API conferidas | Criar e validar o projeto Android mínimo |
| GitHub Actions | [Workflow da API](.github/workflows/api.yml) com lint, testes, cobertura, segurança e artefato para a main | Verificações executadas localmente. Dependências com alertas foram atualizadas e o pacote Linux foi validado | Criar o projeto Android mínimo e adicionar seus checks ao CI quando houver build |
| Migração para Flutter | PR #4 (base Android nativa) fechado. Stack definido: Riverpod, Drift com drift_flutter, dio, go_router, workmanager, flutter_secure_storage, fl_chart e speech_to_text. Leitura de notificações mantida com plugin via platform channel | Versões estáveis mais recentes conferidas no pub.dev (Flutter 3.50.1, Dart 3.14, Riverpod 3.5, Drift 2.35). Ambiente local com JDK Temurin 21 e Android SDK 36 validado pelo flutter doctor | Abrir o PR com o CI da API separado em jobs e atualizar as documentações |
| Separação do CI da API | Workflow da API dividido em jobs por verificação: actionlint, analysis, generated, tests, vulnerabilities, secrets e build | Mesma configuração que passou verde no PR #4, sem nenhum arquivo do app Android nativo | Criar a base do app Flutter com Riverpod e Drift e adicionar seu CI |
| Base do app Flutter | App criado em `mobile/` com Riverpod, Drift, `material_ui` e arquitetura em camadas documentada em `mobile/AGENTS.md`. Tela de histórico com estado vazio e valores em centavos formatados em reais. Workflow do Flutter com formatação, análise, código gerado, testes com cobertura e APK | `flutter analyze` sem issues e cinco testes passando, incluindo recuperação de um lançamento após fechar e reabrir o banco. APK de debug compilado com JDK 21 e aberto no emulador Android 36: app em primeiro plano, banco Drift criado e logcat sem erros. Workflow validado com actionlint | Iniciar a iteração de Contas e Família (cadastro, login e criação da Família na API) |
| Temas do app | Verde pinho no claro e índigo no escuro | Valores registrados na visão geral e conferidos no quadro aprovado do Figma | Usar a paleta nas próximas telas de Contas e Família |
| Especificação das telas | Fluxo de Contas e Família e estados da tela Transações | Layout documentado e conferido com os frames do Figma | Implementar Contas e Família conforme a especificação |
