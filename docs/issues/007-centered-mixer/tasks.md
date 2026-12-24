# Tasks: mixer centralizado

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados, depois de `make check` passar. As linhas da tela são contadas a partir de 1, como na spec.

## Task 1: bloco no centro

**Arquivos:** `internal/tui/layout.go`, `layout_test.go`, `view_test.go`, `language_test.go`

**Produz:** `size.blockTop(content int) int`, `headRows`, `contentOffset` e, nos testes, `tabsLine(t *testing.T, content string) int`

- [ ] Em `TestComposeScreen`, acrescentar à tabela o campo `tabsLine` e passá-lo a `wantScreen`, que põe o conteúdo duas linhas abaixo das abas. O nome, as ações e o rodapé continuam nas mesmas linhas (CA-002):

| Cenário | Linha das abas |
| --- | --- |
| 60×15, conteúdo de 1 linha, com e sem ações | 7 |
| 80×24, conteúdo de 1 linha | 11 |
| 120×40, conteúdo de 1 linha | 19 |
| 60×15, conteúdo de 100 linhas | 3 |

- [ ] Em `view_test.go`, criar `tabsLine`, que devolve a linha da aba ativa (a que contém `[`) e falha se não houver nenhuma. Usá-la em `TestTextsFitSmallestScreen` no lugar de `tabsRow`.
- [ ] Escrever `TestBlockIsCentered` como tabela, com a tela completa e `tabsLine`:

| Cenário | Tamanho | Linha das abas |
| --- | --- | --- |
| Duas saídas e uma entrada (CA-001) | 80×24 | 9 |
| Duas saídas e uma entrada (CA-001) | 120×40 | 17 |
| Carregando (CA-004) | 80×24 | 11 |
| Falha `boom` (CA-004) | 80×24 | 10 |
| Um dispositivo | 60×15 | 6 |
| Três saídas (CA-006) | 60×15 | 3 |
| Oito saídas, com rolagem (CA-006) | 60×15 | 3 |
| As duas abas vazias | 80×24 | 11 |

- [ ] Rodar `go test ./internal/tui` e confirmar a falha: as abas ainda estão na linha 3.
- [ ] Implementar `blockTop` e usá-la em `composeScreen` com o número de linhas de `contentLines`. Trocar `tabsRow` e `contentRow` por `headRows` e `contentOffset`. `TestContentRows` e `TestCentralBlock` passam sem mudança.
- [ ] Rodar `go test ./internal/tui` e confirmar que passa. `TestListHiddenLabelsAndRows` e `TestThreeDevicesFitMinimum` não mudam (CA-006).
- [ ] Rodar `make check`.
- [ ] Commit: `feat: Centraliza o mixer na vertical`

## Task 2: posição estável entre as abas

**Arquivos:** `internal/tui/layout.go`, `list.go`, `list_test.go`, `view.go`, `view_test.go`

**Consome:** `size.blockTop`, `tabsLine`

**Produz:** `listHeight(total, rows int) int`, `model.reservedRows() int`, `regions.reserved`

- [ ] Escrever `TestListHeight` como tabela: com 8 linhas, 0 dispositivos → 1, 1 → 2, 3 → 8 e 4 → 8; com 17 linhas, 2 → 5, 6 → 17 e 7 → 17. Em cada cenário com dispositivos, `listText` devolve o mesmo número de linhas.
- [ ] Escrever `TestBlockStaysInPlace` como tabela. Cada cenário parte de uma tela, envia mensagens e compara `tabsLine` antes e depois:

| Cenário | Tamanho | Mensagens | Antes | Depois |
| --- | --- | --- | --- | --- |
| Aba menor (CA-003) | 80×24, 2 saídas e 1 entrada | `Tab` | 9 | 9 |
| Aba vazia (CA-003) | 80×24, 3 saídas e nenhuma entrada | `Tab` | 8 | 8 |
| Abre na aba menor (CA-003) | 80×24, 1 saída e 2 entradas | `Tab` | 9 | 9 |
| Seleção (CA-003) | 80×24, 2 saídas e 1 entrada | `j`, `k` | 9 | 9 |
| Rolagem (CA-003) | 60×15, 8 saídas e 1 entrada | `j` 4 vezes, `Tab` | 3 | 3 |
| Resize (CA-005) | 80×24, 2 saídas e 1 entrada | 120×40 | 9 | 17 |
| A maior aba ganha um dispositivo (CA-005) | 80×24, 2 saídas e 1 entrada | lista com 3 saídas e 1 entrada | 9 | 8 |
| A maior aba perde um dispositivo (CA-005) | 80×24, 2 saídas e 1 entrada | lista com 1 saída e 1 entrada | 9 | 11 |
| A menor aba ganha um dispositivo | 80×24, 2 saídas e 1 entrada | lista com 2 saídas e 2 entradas | 9 | 9 |
| Atualizações pausadas | 80×24, 2 saídas e 1 entrada | falha `boom` | 9 | 9 |

- [ ] Rodar `go test ./internal/tui` e confirmar a falha: `listHeight` não existe e, depois de criada, o bloco ainda muda de linha com `Tab`.
- [ ] Implementar `listHeight` com `rowsPerDevice`, `reservedRows` com o maior valor entre as duas abas no estado `ready` e zero nos demais, e o uso de `reserved` em `composeScreen`.
- [ ] Rodar `go test ./internal/tui` e confirmar que passa.
- [ ] Rodar `make check`.
- [ ] Commit: `feat: Mantém o mixer no lugar ao trocar de aba`

## Task 3: conclusão

**Arquivos:** `docs/architecture/tui.md`, `docs/issues/007-centered-mixer/status.md`

- [ ] Atualizar a seção "Tela" de `docs/architecture/tui.md`: as linhas do nome, das ações e do rodapé são fixas, o bloco é centralizado na altura, e a altura usada é a da maior aba.
- [ ] Conferir o programa real em 60×15, 80×24 e 120×40, usando só `Tab`, `j`, `k`, `t` e `q` (CA-007).
- [ ] Rodar `make check` (CA-008).
- [ ] Escrever `status.md`.
- [ ] Commit: `docs: Conclui o mixer centralizado`
