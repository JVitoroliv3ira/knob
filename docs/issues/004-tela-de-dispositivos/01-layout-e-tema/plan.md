# Plano: layout e tema

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** dar ao Knob a estrutura da tela, as abas, o aviso de tamanho mínimo e o tema claro e escuro.

## Abordagem

A interface fica em três partes independentes: o layout calcula posições com textos prontos, o tema decide cores e a View junta os dois. O Model guarda só o estado: tamanho, aba e tema.

O tamanho, o suporte a cores e o fundo do terminal chegam como mensagens do Bubble Tea. Nenhuma delas é consultada de forma síncrona.

Alternativas descartadas:

- **`lipgloss.Place` e `JoinVertical` para a tela inteira:** centralizam bem, mas não fixam o rodapé na última linha nem limitam a altura do conteúdo. O cálculo próprio é curto e testável sem estilos.
- **`lipgloss.HasDarkBackground` antes de abrir a interface:** lê o terminal de forma bloqueante e atrasa a abertura, contra o RF-014. `tea.RequestBackgroundColor` responde por mensagem.
- **Pintar o fundo célula por célula:** cada estilo teria de repetir o fundo, e qualquer espaço sem estilo viraria uma falha. `BackgroundColor` e `ForegroundColor` de `tea.View` mudam as cores padrão do terminal, e o Bubble Tea as restaura ao sair.

## Arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `internal/tui/layout.go` | Novo. Medidas, bloco central, posição das regiões e do aviso |
| `internal/tui/theme.go` | Novo. Versões, paleta e regras de detecção e troca |
| `internal/tui/styles.go` | Estilos do Lip Gloss criados a partir do tema |
| `internal/tui/model.go` | Estado, mensagens e teclas |
| `internal/tui/view.go` | Textos da tela e do aviso |
| `go.mod` | `colorprofile` passa a dependência direta |
| `README.md`, `docs/architecture/tui.md` | Estado atual, teclas, regiões e tema |

Cada arquivo `.go`, exceto `styles.go`, tem seu `_test.go`. `internal/audio` e `cmd/knob` não mudam.

## Interfaces internas

    // layout.go
    type size struct{ width, height int }
    func (s size) known() bool // false until the terminal reports its size
    func (s size) fits() bool  // at least 60x15

    type block struct{ left, width int }
    func centralBlock(width int) block

    type regions struct{ name, tabs, content, footer string }
    func composeScreen(s size, r regions) string
    func composeNotice(s size, lines []string) string

    // theme.go
    type variant int // dark is the zero value, then light

    type palette struct{ background, text, accent, secondary string }
    func (v variant) palette() palette

    type theme struct {
        variant variant
        chosen  bool // set by t; a later terminal reply no longer applies
        colors  bool // false until the terminal reports color support
    }
    func (t theme) detected(isDark bool) theme
    func (t theme) toggled() theme

    // styles.go
    type styles struct{ accent, text, secondary lipgloss.Style }
    func newStyles(t theme) styles

    // model.go
    type model struct {
        size   size
        active audio.Direction
        theme  theme
    }

A aba usa `audio.Direction`, que já nomeia entrada e saída. Um tipo novo diria a mesma coisa.

## Decisões

- **Bloco central:** largura `min(72, width-2)` e início em `(width-largura)/2`. Em 60 colunas, começa na coluna 1 e tem 58. Em 120, começa na 24 e tem 72 (colunas contadas a partir de zero).
- **Conteúdo:** ocupa da linha 5 até a antepenúltima, ou seja, `height-6` linhas. O excesso é cortado.
- **Tamanho desconhecido:** antes da primeira `tea.WindowSizeMsg`, a tela fica vazia, em vez de mostrar o aviso por engano.
- **Suporte a cores:** só existe com perfil acima de `colorprofile.ASCII`. Antes de `tea.ColorProfileMsg`, o Knob não aplica cor, para não pintar a tela com `NO_COLOR`.
- **Sem cores:** `newStyles` mantém só o negrito, `View` deixa fundo e texto `nil`, e `toggled` devolve o tema sem mudança.
- **Atalhos:** o rodapé e o aviso são montados pela mesma função, para que `t theme` suma dos dois sem cores.

## Dependência

`github.com/charmbracelet/colorprofile` v0.4.3 passa de indireta para direta, sem mudar de versão. `tea.ColorProfileMsg` expõe um tipo desse pacote, e as constantes necessárias para interpretá-lo só existem nele. Nada novo é baixado.

## Restrições

- Mínimo de 60×15, bloco de até 72 colunas e uma coluna de margem.
- Textos da interface em inglês, exatamente como na spec.
- Funções com até 60 linhas e complexidade cognitiva até 15, como exige o lint.
- Testes não abrem um terminal nem acessam o áudio.
- O layout não conhece estilos, e o tema não conhece o layout.

## Pontos de atenção

- **Resposta de fundo depois do `t`:** a escolha do usuário prevalece (task 2).
- **`NO_COLOR` no primeiro quadro:** nenhuma cor aparece antes de o suporte ser conhecido (task 3).
- **Terminal de 1×1:** o aviso é cortado sem erro e sem passar da tela (task 1).
- **Conteúdo mais alto que o espaço:** o rodapé continua na última linha (task 1).
- **Resize durante o aviso:** o tamanho exibido acompanha, e a aba e o tema são mantidos (task 3).

## Riscos

- **Troca rápida ao abrir:** em um terminal claro, a versão escura pode aparecer por um instante até a resposta do fundo. É a consequência do RF-014, que não espera por ela.
- **Terminal que não permite mudar as cores padrão:** o fundo não muda, e a versão oposta à do terminal fica com pouco contraste. A verificação manual cobre o terminal em uso, dentro e fora do tmux.
- **Valores de `NO_COLOR`:** a biblioteca só reconhece valores booleanos, como `1` e `true`. Um texto como `yes` não desativa as cores.

## Validação

`make check` e a conferência manual do CA-007 com `make run`.
