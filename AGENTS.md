# Desenvolvimento do app de finanças

Estas regras valem para todo o repositório. Na API, siga também as [regras de arquitetura](api/AGENTS.md). No app Flutter, siga também as [regras de arquitetura](mobile/AGENTS.md).

## Branches e pull requests

1. Parta da `main` atualizada e trabalhe em uma branch dedicada à entrega.
2. Execute as verificações relevantes e revise os arquivos do commit. O repositório é público. Mantenha credenciais, configuração pessoal e dados financeiros fora dos commits.
3. Publique a branch e abra um pull request para a `main` usando o GitHub CLI (`gh`). Entregue todas as mudanças, inclusive documentação, por pull request. Faça os ajustes de revisão na branch do próprio PR.
4. Na descrição do PR, registre o que foi feito, as principais decisões, como a entrega foi validada e o que ficou pendente.

## Documentação da entrega

- Mantenha as telas no Figma e as especificações no repositório sincronizadas nos dois sentidos. Ao criar ou alterar uma tela, atualize ambos na mesma entrega. Antes de concluir, confira se títulos, textos, navegação, estados, ações e comportamento de layout correspondem. Registre no PR quais telas e documentos foram atualizados. Se faltar acesso ao Figma ou houver uma divergência pendente, registre o bloqueio no PR e mantenha a sincronização como pendente.

- Mantenha na mesma branch a documentação que mudou com a feature. Atualize a spec, a descrição da funcionalidade ou o README correspondente quando houver mudanças de comportamento, configuração ou instruções de execução.
- Atualize o [plano de desenvolvimento](PLANO-DESENVOLVIMENTO.md) ao concluir uma sessão. Registre a entrega, a validação e o próximo passo. Marque uma tarefa como concluída depois de atender ao seu critério de validação.
- Na API, toda feature deve seguir a estrutura definida em [api/AGENTS.md](api/AGENTS.md). Qualquer mudança nessa arquitetura exige aprovação explícita antes da implementação.
- Ao atualizar as telas no Penpot, mantenha a especificação correspondente em sincronia. Remova quadros e elementos de versões substituídas depois de conferir que os fluxos e componentes ativos já usam a versão atual.
