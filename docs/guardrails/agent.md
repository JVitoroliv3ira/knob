# Guardrails do agente

Limites para qualquer agente de IA que trabalhe neste repositório.

## Escopo

- Faça somente o que a task atual pede. Registre melhorias fora do escopo como pendência no `status.md`, sem implementá-las.
- Não escreva código de produto sem `spec.md`, `plan.md` e `tasks.md` aprovados pelo usuário.
- Se um requisito for ambíguo e a resposta mudar o que será construído, pergunte antes de seguir.
- Se a implementação contrariar um documento aprovado, pare e proponha a mudança no documento.

## Áudio do usuário

- Testes automatizados nunca acessam nem alteram o áudio real da máquina.
- Consultas manuais somente de leitura são permitidas.
- Peça autorização antes de qualquer verificação manual que altere volume, mute ou dispositivo padrão. Anote o estado inicial e restaure-o ao terminar.

## Git

- Trabalhe direto na `main`: não crie branches, worktrees nem pull requests, mesmo que uma skill sugira.
- Faça commits pequenos, com uma única intenção, no formato `tipo: Descrição em português`. Tipos: `feat`, `fix`, `refactor`, `test`, `docs`, `chore` e `ci`.
- Faça push somente quando o usuário pedir.
- Não reescreva histórico publicado nem use force push.
- Não commite segredos, binários ou arquivos temporários.

## Honestidade

- Só declare algo concluído depois de executar a verificação e conferir o resultado.
- Informe testes que falharam e etapas que não foram executadas.
- Não desative, pule ou enfraqueça uma verificação para fazê-la passar.
