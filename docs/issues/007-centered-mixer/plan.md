# Plano: mixer centralizado

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** centralizar as abas e o conteúdo também na vertical, sem que o bloco mude de linha ao trocar de aba.

## Abordagem

A mudança fica toda em `internal/tui`, sem estado novo no Model. A posição é calculada a cada quadro, a partir do tamanho do terminal e das listas.

- **Posição:** `size.blockTop` recebe as linhas do conteúdo e devolve a linha das abas: `(altura - (contentOffset + conteúdo)) / 2`. É a mesma divisão de `composeNotice`, então a linha ímpar sobra embaixo.
- **Sem limites extras:** `contentRows()` já reserva 7 linhas fora do conteúdo. Mesmo com o conteúdo cheio, sobram 5 linhas em volta do bloco: 2 acima e 3 abaixo. Por isso o bloco nunca encosta no nome nem nas ações.
- **Altura estável:** a View informa em `regions.reserved` quantas linhas a maior aba ocupa. `composeScreen` usa o maior valor entre as linhas reservadas e as do texto mostrado. No carregamento e na falha, `reserved` é zero, e vale só o texto.

Alternativas descartadas:

- **`lipgloss.Place`:** centraliza um texto pronto, mas não reserva a altura da outra aba nem mantém o nome e o rodapé fixos.
- **Completar a lista menor com linhas vazias em `body`:** dispensa `reserved`, mas mistura posição com conteúdo.
- **Guardar a linha das abas no Model:** cria um estado que precisaria ser atualizado a cada resize e a cada lista nova.

## Arquivos

| Arquivo | Mudança |
| --- | --- |
| `internal/tui/layout.go` | `blockTop`, `regions.reserved` e `composeScreen` com linha calculada. As constantes `tabsRow` e `contentRow` dão lugar a `headRows` e `contentOffset` |
| `internal/tui/list.go` | `listHeight` |
| `internal/tui/view.go` | `reservedRows`, passado em `regions` |
| `internal/tui/layout_test.go`, `list_test.go`, `view_test.go` | Novas posições e novos cenários |
| `internal/tui/language_test.go` | Localiza as abas pela função de apoio, e não por `tabsRow` |
| `docs/architecture/tui.md` | Seção "Tela" |

## Interfaces

    // internal/tui/layout.go
    const (
        nameRow = 0
        // headRows counts the rows kept above the block: the name and an empty row.
        headRows = 2
        // contentOffset is the distance from the tabs to the content.
        contentOffset = 2
        contentSpare  = 3 // unchanged
    )

    // contentRows keeps its result: height - headRows - contentOffset - contentSpare.
    func (s size) contentRows() int

    // blockTop is the zero-based row of the tabs that centers a block with
    // content rows under them. An odd spare row goes below.
    func (s size) blockTop(content int) int

    // reserved is the least number of content rows used to center the block.
    type regions struct {
        name, tabs, content, actions, footer string
        reserved                             int
    }

    // internal/tui/list.go
    // listHeight is the number of rows listText uses for total devices in rows
    // lines. An empty tab takes one row, for its text.
    func listHeight(total, rows int) int

    // internal/tui/view.go
    // reservedRows is the height of the tallest tab, or zero without a list.
    func (m model) reservedRows() int

## Riscos e casos de borda

Cada caso tem um cenário nas tasks:

- **`listHeight` divergir de `listText`:** o bloco pularia com `Tab`. Um teste compara os dois resultados em várias quantidades de dispositivos.
- **Conteúdo cheio:** o bloco não pode invadir a linha vazia abaixo do nome nem a de cima das ações.
- **`Updates paused` com lista na tela:** o bloco fica na mesma linha, porque o estado continua `ready`.
- **As duas abas vazias:** o bloco é centralizado pela linha de `No output devices`.
- **Dispositivo novo na aba menor:** o bloco não se move enquanto ela não passar da maior.

## Validação

`make check` e uma conferência no programa real, em 60×15, 80×24 e 120×40. Nela, só `Tab`, `j`, `k`, `t` e `q` são usadas: `h`, `l`, `m` e `d` alteram o áudio, e `i` grava a configuração.
