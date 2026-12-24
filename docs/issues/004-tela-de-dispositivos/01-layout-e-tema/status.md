# Status: layout e tema

**Resultado:** layout, tema e a tela com abas, aviso de tamanho e as teclas `Tab`, `t` e `q`/`Ctrl+C` implementados em `internal/tui`. `make check` passa (código 0, 0 issues de lint).

**Critérios de aceite**
- CA-001, CA-002, CA-003, CA-005, CA-006 e CA-008: cobertos pelos testes de `internal/tui` e por `make check`.
- CA-004: cobertos pelos testes do tema e de `TestViewColors`.
- CA-007: parcial. Em pseudoterminal, o programa abre, sai com código 0 com `q` e com `Ctrl+C`, não emite cores com `NO_COLOR=1` e restaura as cores do terminal ao sair. **Pendente:** conferência visual em terminal real, dentro e fora do tmux, com `t`, redimensionamento e fundo claro.

**Desvios**
- Trabalho direto na `main`, sem worktree, conforme AGENTS.md.
- Ajustes de lint nos testes das tasks 1 e 2 entraram no commit da task 3, porque o lint só rodou nela.
- `layout.go` usa `MaxWidth` do Lip Gloss só para cortar texto, como o plano prevê.

**Pendências**
- CA-007 visual (acima).
- Riscos do plano que seguem válidos: troca rápida da versão escura para a clara ao abrir em fundo claro, e terminais que não permitem mudar a cor padrão.
