# Plano: listagem de dispositivos

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** mostrar os dispositivos reais nas abas, com seleção, rolagem e os estados de carregando, vazio e falha.

## Abordagem

`cmd/knob` entrega à interface uma função que consulta os dispositivos. A interface a executa em um `tea.Cmd` ao abrir, e o resultado volta como mensagem. O Model guarda os dispositivos e a seleção de cada aba, e a View os desenha com funções puras.

A rolagem não guarda posição: a janela visível é calculada a cada quadro a partir da seleção e da altura. Assim, um resize nunca deixa a seleção fora da tela.

Alternativas descartadas:

- **Componente `list` do Bubbles:** traz dependência nova, filtro, paginação e teclas próprias, que a spec não pede.
- **Interface Go para a camada de áudio:** há uma só operação, e uma função basta. Os testes passam um fake sem criar tipos.
- **Guardar a posição da rolagem:** exigiria corrigi-la a cada resize e, na 03, a cada mudança da lista.

## Arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `internal/tui/list.go` | Novo. Seleção por aba e janela de rolagem |
| `internal/tui/device.go` | Novo. Texto, estado e barra de um dispositivo |
| `internal/tui/layout.go` | Expor a altura do conteúdo |
| `internal/tui/theme.go`, `styles.go` | Cores Nível e Erro |
| `internal/tui/model.go` | Consulta, estados e teclas `j`/`k` |
| `internal/tui/view.go` | Lista, carregando, vazio, falha, contagem e atalhos |
| `cmd/knob/main.go` | Ligar `audio.ListDevices` à interface |
| `go.mod` | `x/ansi` passa a dependência direta |
| `README.md`, `docs/architecture/tui.md` | Estado atual, lista, seleção e teclas |

`internal/audio` não muda.

## Interfaces internas

    // list.go
    type list struct {
        devices  []audio.Device
        selected int // meaningless while devices is empty
    }
    func newList(devices []audio.Device) list // selects the default, or the first
    func (l list) moved(delta int) list       // stops at both ends

    type window struct{ first, count int }
    func visibleWindow(total, selected, rows int) window
    func hiddenLabel(total int, w window) string // "" when nothing is hidden

    // layout.go
    func (s size) contentRows() int

    // device.go
    func cleanText(s string) string
    func deviceState(d audio.Device) string
    func filledCells(volume, width int) int
    func renderBar(volume int, muted bool, width int, st styles) string
    func renderDevice(d audio.Device, selected bool, width int, st styles) []string // two lines

    // theme.go: palette gains level and failure
    // styles.go: styles gains level and failure lipgloss.Style,
    // and gradient func(steps int) []color.Color, nil without color

    // model.go
    type status int // loading is the zero value, then ready and failed
    type devicesMsg struct {
        devices []audio.Device
        err     error
    }
    func New(load func() ([]audio.Device, error)) tea.Model

    // cmd/knob/main.go
    type loadFunc func(context.Context) ([]audio.Device, error)
    func run(stderr io.Writer, load loadFunc, opts ...tea.ProgramOption) int

`run` cria um contexto cancelado ao retornar e o repassa a `load`. `main` usa `audio.ListDevices` com `language.Tag{}`, que vale português do Brasil.

## Decisões

- **Janela:** com `rows` linhas de conteúdo, todos aparecem se `3*total-1 <= rows`. Senão, aparecem `rows/3`, com o selecionado no centro quando possível: `first = clamp(selected-count/2, 0, total-count)`.
- **Indicação de ocultos:** fica na última linha do conteúdo. Em 60×15, ela vem logo abaixo do terceiro dispositivo. Com sobra de altura, fica uma linha vazia antes dela, como no desenho da spec.
- **Primeira linha do dispositivo:** 2 colunas para o marcador, o nome, no mínimo 2 espaços e o estado à direita.
- **Segunda linha:** 2 colunas de recuo, a barra, 2 espaços e a porcentagem alinhada à direita em 5 colunas. A barra tem `width-9`: 49 em 60 colunas e 63 no bloco de 72.
- **Barra:** `filledCells` arredonda, mas devolve de 1 a `width-1` para volumes de 1 a 99.
- **Gradiente:** `lipgloss.Blend1D` calcula um tom por coluna. O contraste mínimo medido foi 7,1:1 no tema escuro e 6,2:1 no claro.
- **Mudo desconhecido:** a barra usa a cor normal, porque não se sabe se está mudo. O estado já diz `mute unknown`.
- **Limpeza de textos:** `cleanText` remove sequências ANSI, troca caracteres de controle por espaço e remove controles de direção de texto, que poderiam inverter a linha. Vale para nomes e para a causa da falha.

## Dependência

`github.com/charmbracelet/x/ansi` v0.12.0 passa de indireta para direta, na mesma versão. O Lip Gloss não expõe a remoção de sequências nem o corte com `…`, e fazer os dois à mão erraria com caracteres largos. Nada novo é baixado.

## Restrições

- Textos da interface em inglês, exatamente como na spec.
- Funções com até 60 linhas e complexidade cognitiva até 15, como exige o lint.
- Testes não acessam o áudio: todos passam um fake, inclusive os de `cmd/knob`.
- A interface diferencia as falhas com `errors.Is`, nunca pelo texto.

## Pontos de atenção

- **Teclas antes da resposta:** `j` e `k` durante o carregamento não fazem nada nem causam erro (task 3).
- **Resposta durante o aviso de tamanho:** a lista aparece quando a tela volta (task 3).
- **Aba vazia ao lado de uma cheia:** `j` e `k` na vazia não afetam a outra (task 3).
- **Nome com quebra de linha:** não desalinha a lista (task 2).
- **Causa longa ou com várias linhas:** não passa de 3 linhas nem da largura (task 3).

## Riscos

- `ListDevices` pode ser substituída na subentrega 03, que recebe a lista por outro caminho. Por isso, a interface só depende da assinatura de `load`.
- Ao sair durante o carregamento, a consulta pode continuar por alguns instantes fora do Knob. Ela é somente leitura e curta. O encerramento garantido é requisito da 03.

## Validação

`make check` e a conferência manual do CA-008, comparando a tela com `wpctl status`.
