# Contas e acesso à Família

Cada pessoa tem uma conta individual com nome, identificador de login e senha. A **Família** é o espaço financeiro compartilhado na interface. O backend representa esse espaço como uma organização (`organization`) e vincula cada conta por meio de uma associação (`organization_membership`).

## Cadastro e pareamento

1. A primeira pessoa cria sua conta e a Família.
2. Nas configurações da Família, ela gera um convite de uso único, com validade de 24 horas.
3. A segunda pessoa cria sua própria conta com o convite, entra na mesma Família e baixa os dados compartilhados.
4. Se alguém trocar de aparelho, basta entrar na conta existente para baixar os dados novamente.

## Telas de Contas e Família

A referência de desenho usa 412 × 915 dp. Cada tela tem um título próprio. O conteúdo respeita a área segura do Android e pode rolar quando houver pouco espaço ou quando o teclado estiver aberto.

| Tela | Conteúdo e ações | Alinhamento |
| --- | --- | --- |
| Entrar | Usuário, senha, **Entrar** e **Criar conta**. Ao autenticar, abrir Início. | Centralizar verticalmente o bloco completo quando houver espaço. |
| Criar conta | Nome, usuário, senha, **Continuar** e **Voltar**. Continuar leva à escolha da Família. | Posicionar o bloco um pouco acima do centro e permitir rolagem. |
| Sua família | **Criar uma família** e **Entrar com convite**. | Centralizar o título e as ações como um bloco. |
| Criar família | Nome da família, **Criar família** e **Voltar**. A confirmação conclui o cadastro e cria a Família. | Centralizar verticalmente o bloco completo quando houver espaço. |
| Entrar com convite | Código, **Entrar na família** e **Voltar**. A confirmação conclui o cadastro e vincula a conta à Família e abre Início. | Centralizar verticalmente o bloco completo quando houver espaço. |
| Família | Nome no cabeçalho, código do convite quando disponível, lista de membros e **Abrir comprinhas**. Mostrar que o convite é de uso único e vale por 24 horas. | Exibir o convite acima da lista de membros e a ação de navegação no rodapé, acima da área segura. |

## Identidade e permissões

- Na lista de membros, mostrar o nome e identificar a conta autenticada com **Você**. Mostrar **Remover** ao lado de outros membros quando a conta autenticada tiver permissão para removê-los.
- **Remover** abre uma confirmação com o nome da pessoa e informa que ela perderá o acesso à Família. Após confirmar, atualizar a lista na própria tela. **Cancelar** fecha a confirmação. A autorização deve ser validada pela API.

- No MVP, cada conta participa de uma Família. Os dois membros podem consultar as finanças individuais e o total da Família.
- Cada transação tem uma pessoa responsável e uma autoria. Em Comprinhas, a conta autenticada é a autora e responsável pela compra, tanto no cadastro manual quanto no Chat. A API identifica a conta pela sessão.
- Cada pessoa mantém o próprio salário. As duas rendas são visíveis na Família e entram no total compartilhado. O salário só pode ser alterado pela própria pessoa.
- O cartão fica na Família e pode ter um titular identificado. Associar uma compra a um cartão preserva a pessoa responsável pela compra.
- A API verifica a associação à Família em todas as operações, inclusive sincronização e relatórios. Referências a pessoas, categorias e cartões devem pertencer à mesma Família.

## Sessão do servidor e desbloqueio local

- `POST /auth/register` cadastra uma conta com uma nova Família ou com um convite.
- `POST /auth/login` recebe identificador e senha via HTTPS e retorna um token de sessão individual.
- O servidor persiste somente o hash da senha. O app guarda o token com o pacote flutter_secure_storage, que usa o Android Keystore por baixo.
- O bloqueio local pode usar biometria ou credencial do aparelho. Uma sessão existente permite registrar offline após desbloquear. Se o token expirar, o app preserva os dados e operações pendentes até a pessoa autenticar novamente.
- Encerrar a sessão desvincula o aparelho. O app pede confirmação antes de descartar alterações que ainda não chegaram ao servidor.
