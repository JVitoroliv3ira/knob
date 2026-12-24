# Tasks: layout e tema

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados. Todos os arquivos ficam em `internal/tui`, salvo indicação. As assinaturas estão em [Interfaces internas](plan.md#interfaces-internas).

## Task 1: layout

**Arquivos:** `layout.go`, `layout_test.go`

**Produz:** `size`, `block`, `regions`, `centralBlock`, `composeScreen` e `composeNotice`

- [x] Escrever `TestSizeFits`: 60×15 e 120×40 cabem; 59×15 e 60×14 não cabem. `size{}` não é conhecido, e 1×1 é.
- [x] Escrever `TestCentralBlock`:

| Largura | Início | Largura do bloco |
| --- | --- | --- |
| 60 | 1 | 58 |
| 73 | 1 | 71 |
| 74 | 1 | 72 |
| 80 | 4 | 72 |
| 120 | 24 | 72 |

- [x] Escrever `TestComposeScreen` com textos sem estilo, em 60×15, 80×24 e 120×40. Em todos os tamanhos:
  - há exatamente `height` linhas, e nenhuma passa de `width` (medida com `lipgloss.Width`);
  - o nome está na linha 1 e o rodapé na última, ambos após uma coluna de margem;
  - as abas estão na linha 3 e o conteúdo começa na 5, ambos no início do bloco central;
  - as linhas 2, 4 e a penúltima estão vazias.
- [x] Acrescentar à tabela um conteúdo com 100 linhas de 200 colunas em 60×15: aparecem 9 linhas de 58 colunas, e o rodapé continua na última.
- [x] Escrever `TestComposeNotice` com `[]string{"Terminal too small", "Resize to at least 60×15"}`:

| Tamanho | Resultado |
| --- | --- |
| 50×10 | Linhas 5 e 6, com 16 e 13 espaços antes do texto |
| 10×2 | `Terminal t` e `Resize to` seguido de um espaço |
| 10×1 | Só `Terminal t` |
| 1×1 | Só `T` |

- [x] Rodar `go test ./internal/tui` e confirmar a falha por `composeScreen` não existir.
- [x] Implementar `layout.go`. O corte usa `MaxWidth` do Lip Gloss, que respeita estilos e largura exibida. Espaços livres ímpares arredondam para baixo.
- [x] Rodar `go test ./internal/tui` e confirmar que passa.
- [x] Commit: `feat: Adiciona cálculo do layout`

## Task 2: tema

**Arquivos:** `theme.go`, `theme_test.go`

**Produz:** `variant` (`dark`, `light`), `palette`, `theme`, `detected` e `toggled`

- [x] Escrever `TestThemeVariant`, orientado a tabela, partindo de `theme{colors: true}` salvo indicação:

| Cenário | Ações | Versão |
| --- | --- | --- |
| Sem resposta | nenhuma | Escura |
| Fundo claro | `detected(false)` | Clara |
| Fundo escuro | `detected(true)` | Escura |
| Troca | `toggled()` | Clara |
| Vai e volta | `toggled()` duas vezes | Escura |
| Troca após detecção | `detected(false)`, `toggled()` | Escura |
| Resposta tardia | `toggled()`, `detected(true)` | Clara |
| Sem cores | `theme{}` com `toggled()` | Escura, e `chosen` continua `false` |

- [x] Escrever `TestPaletteContrast`: para `dark` e `light`, o contraste WCAG de `text`, `accent` e `secondary` com `background` é de pelo menos 4,5. O cálculo fica em uma função auxiliar do teste.
- [x] Rodar `go test ./internal/tui` e confirmar a falha por `theme` não existir.
- [x] Implementar `theme.go` com as cores do RF-012, sem Nível nem Erro.
- [x] Rodar `go test ./internal/tui` e confirmar que passa.
- [x] Commit: `feat: Adiciona tema claro e escuro`

## Task 3: tela, abas e teclas

**Arquivos:** `model.go`, `view.go`, `styles.go`, `model_test.go`, `view_test.go`, `go.mod`

**Consome:** tudo o que as tasks 1 e 2 produzem

**Produz:** `New() tea.Model`, sem mudança na assinatura

- [ ] Criar em `model_test.go` a função auxiliar `send(m tea.Model, msgs ...tea.Msg) tea.Model`, que aplica as mensagens em ordem. Mover `TestViewShowsNameAndQuitShortcut` para `view_test.go`, enviando antes `tea.WindowSizeMsg{Width: 80, Height: 24}`: a tela agora depende do tamanho (RF-005).
- [ ] Ampliar `TestQuitKeys` com `q` e `Ctrl+C` em 80×24 e com o aviso na tela, em 59×15.
- [ ] Escrever `TestTabs` em 80×24, verificando a aba entre colchetes e o texto provisório:

| Teclas | Aba ativa | Texto |
| --- | --- | --- |
| nenhuma | `[Outputs]` | `Outputs will be listed here` |
| `Tab` | `[Inputs]` | `Inputs will be listed here` |
| `Tab`, `Tab` | `[Outputs]` | `Outputs will be listed here` |
| `h`, `j`, `k`, `l` | `[Outputs]` | `Outputs will be listed here` |

- [ ] Escrever `TestSizeNotice`:
  - 59×15 e 60×14 mostram `Terminal too small`, `Resize to at least 60×15` e o tamanho atual, como `Current size: 59×15`, e não mostram `Knob`;
  - passar de 59×15 para 50×12 atualiza para `Current size: 50×12`;
  - em 10×2, a tela tem até 2 linhas de até 10 colunas;
  - `Tab` durante o aviso não muda a aba ao voltar para 60×15;
  - `Inputs` ativa antes do aviso continua ativa depois dele;
  - `t` durante o aviso troca o fundo na hora e mantém a troca ao voltar para 60×15.
- [ ] Escrever `TestViewColors`, com `tea.ColorProfileMsg` e verificando `BackgroundColor`, `ForegroundColor` e atalhos em 80×24 e em 59×15:

| Cenário | Fundo | Texto | Atalhos em 80×24 | Atalhos em 59×15 |
| --- | --- | --- | --- | --- |
| Perfil ainda desconhecido | `nil` | `nil` | `tab switch · q quit` | `q quit` |
| `ASCII` | `nil` | `nil` | `tab switch · q quit` | `q quit` |
| `ASCII` com `t` | `nil` | `nil` | `tab switch · q quit` | `q quit` |
| `TrueColor` | `#1B1A20` | `#ECEAF0` | `tab switch · t theme · q quit` | `t theme · q quit` |
| `ANSI` com fundo branco | `#FAF9FB` | `#26242C` | `tab switch · t theme · q quit` | `t theme · q quit` |
| `TrueColor` com `t` | `#FAF9FB` | `#26242C` | `tab switch · t theme · q quit` | `t theme · q quit` |

- [ ] Nos três cenários sem cores, verificar também que o conteúdo não tem sequência de cor (`38;` nem `48;`).
- [ ] Escrever `TestViewBeforeSize`: sem `tea.WindowSizeMsg`, o conteúdo é vazio e `AltScreen` é `true`.
- [ ] Escrever `TestInitRequestsBackground`: o comando devolvido por `New().Init()` gera a mesma mensagem que `tea.RequestBackgroundColor()`.
- [ ] Rodar `go test ./internal/tui` e confirmar que os cenários novos falham.
- [ ] Implementar `newStyles`, o `Update` e a `View`. O nome e a aba ativa usam destaque com negrito. A aba inativa, o texto provisório e os atalhos usam o secundário. No aviso, o título usa destaque com negrito, e as medidas usam o texto principal. `Update` delega as teclas a uma função própria.
- [ ] Rodar `go mod tidy` e confirmar com `git diff go.mod go.sum` que só `colorprofile` mudou, de indireta para direta.
- [ ] Rodar `go test ./...` e confirmar que passa.
- [ ] Commit: `feat: Adiciona abas, tema e aviso de tamanho à tela`

## Task 4: verificação e conclusão

**Arquivos:** `README.md`, `docs/architecture/tui.md`, `status.md`

- [ ] Atualizar o `README.md`: estado atual, teclas `Tab` e `t` e tamanho mínimo de 60×15.
- [ ] Atualizar `docs/architecture/tui.md`: regiões da tela, tamanho mínimo, papéis das cores, regra de `NO_COLOR` e mapa de teclas do RF-011.
- [ ] Rodar `make check` e confirmar o código 0 (CA-008).
- [ ] Conferir em um terminal real (CA-007): abertura, `Tab`, `t`, resize abaixo e acima do mínimo, `NO_COLOR=1 make run` e cores do terminal restauradas ao sair com `q` e com `Ctrl+C`. Repetir dentro e fora do tmux. O que o agente não puder ver fica para o usuário confirmar.
- [ ] Escrever `status.md` com os critérios atendidos, desvios e pendências.
- [ ] Commit: `docs: Conclui layout e tema`
