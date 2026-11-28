# Contas e acesso à Família

Cada pessoa tem uma conta individual com nome, identificador de login e senha. A **Família** é o espaço financeiro compartilhado na interface. O backend representa esse espaço como uma organização (`organization`) e vincula cada conta por meio de uma associação (`organization_membership`).

## Cadastro e pareamento

1. A primeira pessoa cria sua conta e a Família.
2. Nas configurações da Família, ela gera um convite de uso único, com validade de 24 horas.
3. A segunda pessoa cria sua própria conta com o convite, entra na mesma Família e baixa os dados compartilhados.
4. Se alguém trocar de aparelho, basta entrar na conta existente para baixar os dados novamente.

## Identidade e permissões

- No MVP, cada conta participa de uma Família. Os dois membros podem consultar as finanças individuais e o total da Família.
- Cada transação tem uma pessoa responsável e uma autoria. O app sugere quem está usando o celular como responsável, que pode escolher o outro membro ao lançar uma compra. A API identifica o autor pela sessão.
- Cada pessoa mantém o próprio salário. As duas rendas são visíveis na Família e entram no total compartilhado. O salário só pode ser alterado pela própria pessoa.
- O cartão fica na Família e pode ter um titular identificado. Associar uma compra a um cartão preserva a pessoa responsável pela compra.
- A API verifica a associação à Família em todas as operações, inclusive sincronização e relatórios. Referências a pessoas, categorias e cartões devem pertencer à mesma Família.

## Sessão do servidor e desbloqueio local

- `POST /auth/register` cadastra uma conta com uma nova Família ou com um convite.
- `POST /auth/login` recebe identificador e senha via HTTPS e retorna um token de sessão individual.
- O servidor persiste somente o hash da senha. O app guarda o token com o pacote flutter_secure_storage, que usa o Android Keystore por baixo.
- O bloqueio local pode usar biometria ou credencial do aparelho. Uma sessão existente permite registrar offline após desbloquear. Se o token expirar, o app preserva os dados e operações pendentes até a pessoa autenticar novamente.
- Encerrar a sessão desvincula o aparelho. O app pede confirmação antes de descartar alterações que ainda não chegaram ao servidor.
