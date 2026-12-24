# Tasks: listagem de dispositivos

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados, depois de `make lint` passar. Todos os arquivos ficam em `internal/tui`, salvo indicação. As assinaturas estão em [Interfaces internas](plan.md#interfaces-internas).

## Task 1: seleção e rolagem

**Arquivos:** `list.go`, `list_test.go`, `layout.go`, `layout_test.go`

**Produz:** `list`, `newList`, `moved`, `window`, `visibleWindow`, `hiddenLabel` e `size.contentRows`

- [x] Escrever `TestNewListSelection`: seleciona o padrão no meio da lista; sem padrão, com padrão desconhecido (`nil`) ou com lista vazia, `selected` é 0.
- [x] Escrever `TestListMoved`, com 3 dispositivos: de 0, `+1` vai a 1 e `-1` fica em 0; de 2, `+1` fica em 2. Com lista vazia, continua em 0.
- [x] Escrever `TestVisibleWindow`, verificando também `hiddenLabel`:

| Total | Selecionado | Linhas | Início | Quantidade | Indicação |
| --- | --- | --- | --- | --- | --- |
| 0 | 0 | 9 | 0 | 0 | vazia |
| 3 | 2 | 9 | 0 | 3 | vazia |
| 4 | 0 | 11 | 0 | 4 | vazia |
| 4 | 0 | 10 | 0 | 3 | `↓ 1 more` |
| 8 | 0 | 9 | 0 | 3 | `↓ 5 more` |
| 8 | 4 | 9 | 3 | 3 | `↑ 3 more · ↓ 2 more` |
| 8 | 7 | 9 | 5 | 3 | `↑ 5 more` |

- [x] Escrever `TestContentRows`: 9 linhas em 60×15, 18 em 80×24 e 0 em 60×5.
- [x] Rodar `go test ./internal/tui` e confirmar a falha por `newList` não existir.
- [x] Implementar `list.go`. `contentLines` passa a usar `contentRows`, para que a altura tenha uma só fonte.
- [x] Rodar `go test ./internal/tui` e confirmar que passa.
- [ ] Commit: `feat: Adiciona seleção e rolagem de dispositivos`

## Task 2: aparência do dispositivo

**Arquivos:** `device.go`, `device_test.go`, `theme.go`, `theme_test.go`, `styles.go`, `go.mod`

**Produz:** `cleanText`, `deviceState`, `filledCells`, `renderBar`, `renderDevice` e as cores Nível e Erro

- [x] Escrever `TestCleanText`:

| Entrada | Resultado |
| --- | --- |
| `Áudio interno` | sem mudança |
| `A\x1b[31mB\x1b[0mC` | `ABC` |
| `A\x1b]0;evil\x07B` | `AB` |
| `A\nB\tC` | `A B C` |
| `A\u202eB` | `AB` |

- [x] Escrever `TestDeviceState` com as nove combinações de `Default` e `Muted` em `true`, `false` e `nil`. Exemplos: vazio, `default`, `muted`, `default · muted` e `default unknown · mute unknown`.
- [x] Escrever `TestFilledCells`, com largura 49: 0 → 0, 1 → 1, 40 → 20, 99 → 48, 100 → 49 e 108 → 49.
- [x] Escrever `TestRenderDevice` sem cores, em 58 e 72 colunas. Toda linha respeita a largura, e:
  - o selecionado começa com `❯ `, e os demais, com dois espaços;
  - o estado termina na última coluna, assim como a porcentagem, como `40%` e `108%`;
  - um nome de 100 letras e outro com 60 caracteres `音` terminam em `…`, com pelo menos 2 espaços antes do estado;
  - volume `nil` mostra `unknown`, sem `█`, `░` nem `%`.
- [x] Escrever `TestRenderBarColors`, nas duas versões do tema:

| Cenário | Cor da parte cheia |
| --- | --- |
| 100% | Só Nível |
| 101% | Primeira coluna em Nível, última em Erro |
| 108%, mudo | Só Secundário |
| 108%, sem suporte a cores | Nenhuma sequência `38;` |

- [x] Ampliar `TestPaletteContrast` com `level`, `failure` e os 63 tons do gradiente, com pelo menos 4,5.
- [x] Rodar `go test ./internal/tui` e confirmar a falha por `renderDevice` não existir.
- [x] Implementar `device.go` e as cores do RF-012 da subentrega 01: Nível `#5FD7A0` e `#0B6B45`, Erro `#FF8080` e `#B3261E` (escuro e claro). A parte vazia da barra usa Secundário.
- [x] Rodar `go mod tidy` e confirmar com `git diff go.mod go.sum` que só `x/ansi` mudou, de indireta para direta.
- [x] Rodar `go test ./internal/tui` e confirmar que passa.
- [ ] Commit: `feat: Adiciona aparência dos dispositivos`

## Task 3: consulta e tela

**Arquivos:** `model.go`, `view.go`, `model_test.go`, `view_test.go`, `cmd/knob/main.go`, `cmd/knob/main_test.go`

**Consome:** tudo o que as tasks 1 e 2 produzem

**Produz:** `New(load func() ([]audio.Device, error)) tea.Model` e `run(stderr, load, opts...)`

- [x] Adaptar os testes atuais à nova assinatura de `New`. Em `TestTabs`, o texto provisório dá lugar a `Loading devices…`. `TestInitRequestsBackground` passa a verificar que o lote de `Init` contém o pedido de fundo e um `devicesMsg` com o resultado de `load`. As duas mudanças vêm da spec (RF-012).
- [x] Escrever `TestDeviceList` em 80×24, com 2 saídas e 1 entrada: a aba mostra `[Outputs 2]` e `Inputs 1`, só os seus dispositivos e na ordem recebida.
- [x] Escrever `TestSelection`, verificando qual nome tem `❯`:
  - abre no padrão de cada aba;
  - `j` e `k` movem e param nas pontas;
  - a seleção de `Outputs` é mantida após `Tab` duas vezes, após resize e após o aviso de tamanho;
  - `j` durante o aviso não muda a seleção;
  - `j` e `k` durante o carregamento e em uma aba vazia não têm efeito em nenhuma aba.
- [x] Escrever `TestListScrolls`: com 8 saídas em 60×15, percorrer a lista com `j` até o fim. A cada passo, o selecionado está visível, há exatamente 3 dispositivos com as duas linhas, e o rodapé está na última linha.
- [x] Escrever `TestMoveShortcut`: `j/k move · tab switch · q quit` com 2 dispositivos na aba; sem `j/k move` com 0 ou 1, no carregamento, na falha e no aviso.
- [x] Escrever `TestOtherStates`:
  - aba vazia mostra `No output devices` ou `No input devices`, com a contagem `0`;
  - cada erro de `internal/audio`, embrulhado com `%w`, mostra `Could not read audio devices`, a orientação da spec e a causa, com as abas sem número;
  - um erro qualquer mostra o título e a causa, sem orientação;
  - uma causa de 1.000 letras com quebras de linha e sequências de controle ocupa no máximo 3 linhas dentro da largura;
  - no carregamento e na falha, `Tab`, `t` e `q` funcionam;
  - uma resposta recebida durante o aviso aparece ao voltar para 60×15.
- [x] Adaptar `cmd/knob/main_test.go` com um `load` falso e escrever `TestRunCancelsLoad`: um `load` que só termina com o contexto é liberado depois que `q` encerra o programa.
- [ ] Rodar `go test ./...` e confirmar que os cenários novos falham.
- [x] Implementar os estados, a consulta em `Init`, as teclas e a View. Remover `placeholder`. Ligar `audio.ListDevices` em `cmd/knob/main.go`.
- [x] Rodar `go test ./...` e confirmar que passa.
- [ ] Commit: `feat: Lista os dispositivos de áudio na tela`

## Task 4: verificação e conclusão

**Arquivos:** `README.md`, `docs/architecture/tui.md`, `status.md`

- [x] Atualizar o `README.md`: a tela lista os dispositivos, `j`/`k` movem a seleção, e a lista ainda não se atualiza sozinha. Incluir o `pw-dump` nos requisitos.
- [x] Atualizar `docs/architecture/tui.md`: estados da consulta, seleção, rolagem, cores Nível e Erro, gradiente e mapa de teclas.
- [x] Rodar `make check` e confirmar o código 0 (CA-009).
- [x] Conferir em um terminal real (CA-008) com `make run`, comparando com `wpctl status`, somente leitura: nomes, volumes, mudo e padrão, nos dois temas e com `NO_COLOR=1`. Executar também com o `pw-dump` fora do `PATH` e confirmar a tela de falha. O que o agente não puder ver fica para o usuário confirmar.
- [x] Escrever `status.md` com os critérios atendidos, desvios e pendências.
- [ ] Commit: `docs: Conclui listagem de dispositivos`
