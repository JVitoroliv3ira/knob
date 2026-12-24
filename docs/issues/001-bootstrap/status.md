# Status: bootstrap do projeto

**Resultado:** o Knob abre em tela cheia com `Knob` e `q quit`, fecha com `q` e `Ctrl+C` (código 0) e mostra falhas em stderr com código 1. Makefile, lint e CI estão configurados.

## Critérios

- **CA-001:** atendido. Verificado em pseudoterminal: `Knob` e `q quit` na tela, `q` e `Ctrl+C` com código 0, tela alternativa aberta e fechada.
- **CA-002:** atendido. Sem terminal, a saída é `knob: bubbletea: error opening TTY: ...` com código 1.
- **CA-003:** atendido. `make check` passou em clone limpo em diretório temporário.
- **CA-004:** atendido. `make lint` falhou isoladamente para gofmt, errcheck e funlen, em cópias temporárias. `make fmt` corrigiu o caso de gofmt.
- **CA-005:** pendente. Depende do push e da autorização do usuário.

## Desvios

- `cmd/knob/main.go`: o errcheck do lint apontou `fmt.Fprintf` no stderr. A escrita passou a ser descartada explicitamente, com comentário. Registrado no ledger.
- Escopo de trabalho: direto na `main`, sem worktree, como manda o AGENTS.md.

## Pendências

- CA-005: push para a `main` e conferência dos jobs `test` e `lint` no GitHub.
