# Status: mixer centralizado

**Resultado:** as abas e o conteúdo ficam no centro do terminal, na horizontal e na vertical, e o bloco não muda de linha com `Tab`, `j` ou `k`. O nome, as ações e o rodapé continuam nas bordas. `make check` passa.

## Critérios

- **CA-001 a CA-006:** atendidos, com `TestComposeScreen`, `TestBlockIsCentered`, `TestBlockStaysInPlace` e `TestListHeight`.
- **CA-007:** atendido. O programa real foi conferido no tmux em 60×15, 80×24 e 120×40, com três saídas e duas entradas: as abas ficaram nas linhas 3, 8 e 16, também depois de `Tab`, `j`, `k` e `t`, e acompanharam o resize. O áudio e a configuração não foram alterados.
- **CA-008:** atendido.

## Desvios

Nenhum.

## Pendências

Nenhuma.
