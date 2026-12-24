# Tasks: volume e ganho

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados, depois de `make lint` passar. As assinaturas estão em [Interfaces internas](plan.md#interfaces-internas), e as regras, em [Decisões](plan.md#decisões).

## Task 1: comando de volume

**Arquivos:** `internal/audio/control.go`, `control_test.go`, `pactl.go`, `pactl_test.go`, `device.go`, `pipewire.go`, `pipewire_decode.go`

**Produz:** `ChangeVolume`, `ErrRefused`, `parseDeviceID` e `runControl`

- [x] Escrever `TestParseDeviceID`:

| ID | Direção | Nome |
| --- | --- | --- |
| `output:alsa_output.pci` | `Output` | `alsa_output.pci` |
| `input:bluez_input.F4:9D` | `Input` | `bluez_input.F4:9D` |
| `alsa_output.pci`, `other:x`, `output:` e vazio | Erro | |

- [x] Escrever `TestChangeVolume`. Um `pactl` falso, em um diretório temporário que substitui o `PATH`, grava um argumento por linha e o valor de `LC_ALL`:

| ID | Pontos | Argumentos |
| --- | --- | --- |
| `output:spk` | 5 | `--`, `set-sink-volume`, `spk`, `+5%` |
| `output:spk` | -5 | `--`, `set-sink-volume`, `spk`, `-5%` |
| `input:mic` | 2 | `--`, `set-source-volume`, `mic`, `+2%` |

  Em todos, `LC_ALL` é `C`. Um ID inválido devolve erro sem executar o `pactl`.
- [x] Escrever `TestChangeVolumeToolNotFound`: com o `PATH` em um diretório vazio, o erro é `ErrToolNotFound` e o texto é `audio tool not found: pactl`.
- [x] Escrever `TestRunControl`:

| Cenário | Erro |
| --- | --- |
| Sai com 0 | Nenhum |
| Escreve `No such entity` em stderr e sai com 1 | `ErrRefused`, com a causa e o nome da ferramenta |
| Sai com 1 sem escrever nada | `ErrRefused`, com `exit status 1` |
| Prazo 0 | `ErrTimeout`, com o nome da ferramenta |
| Contexto já cancelado | `context.Canceled` |

- [x] Escrever `TestRunControlStops`: o script grava seu PID e executa `exec sleep 60`. Depois que o PID existe, o teste cancela o contexto. Quando `runControl` retorna, `syscall.Kill(pid, 0)` devolve `ESRCH`. Extrair de `TestStreamCommandStops` a leitura do PID, para os dois testes usarem.
- [x] Rodar `go test ./internal/audio` e confirmar a falha por `ChangeVolume` não existir.
- [x] Implementar. `commandError` ganha o parâmetro `kind`, e as chamadas atuais passam `ErrServiceUnavailable`. `pipewire_decode.go` monta o ID com `deviceID`. `runControl` usa `waitDelay`. Mudar o texto de `ErrTimeout`.
- [x] Rodar `go test -race ./internal/audio` e confirmar que passa, sem mudar os cenários de `TestStreamCommand`.
- [x] Commit: `feat: Altera o volume de um dispositivo`

## Task 2: cálculo dos pontos

**Arquivos:** `internal/tui/volume.go`, `volume_test.go`

**Produz:** `fitDelta`, `volumeChange` e `pressed`

- [ ] Escrever `TestFitDelta`:

| Volume | Pedido | Resultado |
| --- | --- | --- |
| 76 | 5 e -5 | 5 e -5 |
| 0 | 5 e -5 | 5 e 0 |
| 3 | 5 e -5 | 5 e -3 |
| 148 | 5 e -5 | 2 e -5 |
| 150 | 5 e -5 | 0 e -5 |
| 160 | 5 e -5 | 0 e -5 |
| 40 | 200 e -200 | 110 e -40 |

- [ ] Escrever `TestVolumeChangePressed`, partindo de um comando de +5 já enviado:

| `from` | `target` | Teclas | `pending` | `target` final |
| --- | --- | --- | --- | --- |
| 50 | 55 | `l l l` | 15 | 70 |
| 50 | 55 | `l h` | 0 | 55 |
| 140 | 145 | `l l l` | 5 | 150 |
| 140 | 145 | `l l l h` | 0 | 145 |
| 5 | 0 | `h h l` | 5 | 5 |

  Na última linha, o comando enviado é de -5.
- [ ] Rodar `go test ./internal/tui` e confirmar a falha por `fitDelta` não existir.
- [ ] Implementar `volume.go` só com o cálculo. Nesta task, `volumeChange` tem só `target` e `pending`: os outros campos, ainda sem uso, reprovariam o lint e entram na task 4 com as mensagens.
- [ ] Rodar `go test ./internal/tui` e confirmar que passa.
- [ ] Commit: `feat: Calcula os passos de volume dentro dos limites`

## Task 3: rodapé de duas linhas

**Arquivos:** `internal/tui/layout.go`, `layout_test.go`, `list_test.go`, `view_test.go`

**Produz:** `regions.actions` e a nova altura do conteúdo

Os testes abaixo mudam porque a spec mudou o rodapé (RF-010 e RF-012).

- [ ] Atualizar `TestContentRows`: 8 linhas em 60×15, 17 em 80×24 e 0 em 60×5.
- [ ] Atualizar `TestComposeScreen` e `wantScreen`: `actions: "h/l volume"` aparece na penúltima linha, e `footer`, na última. O conteúdo longo em 60×15 é cortado em 8 linhas. Acrescentar um cenário com `actions` vazia, em que a penúltima linha fica vazia e o rodapé não muda de lugar.
- [ ] Acrescentar a `TestVisibleWindow`, com 8 linhas:

| Total | Selecionado | Início | Quantidade | Indicação |
| --- | --- | --- | --- | --- |
| 3 | 2 | 0 | 3 | vazia |
| 4 | 0 | 0 | 2 | `↓ 2 more` |
| 8 | 4 | 3 | 2 | `↑ 3 more · ↓ 3 more` |

- [ ] Atualizar `TestListScrolls` para 2 dispositivos por vez. Em `TestListHiddenLabelsAndRows`, a indicação passa para `lines[11]`, com os textos `↓ 6 more`, `↑ 3 more · ↓ 3 more` e `↑ 6 more`.
- [ ] Escrever `TestThreeDevicesFitMinimum`: em 60×15, 3 saídas aparecem inteiras, sem indicação de ocultos.
- [ ] Rodar `go test ./internal/tui` e confirmar que esses cenários falham.
- [ ] Implementar: `contentSpare` igual a 3 e `actions` na linha `s.height-2`. Ignorar linhas negativas ao compor a tela.
- [ ] Rodar `go test ./internal/tui` e confirmar que passa.
- [ ] Commit: `feat: Reserva uma linha do rodapé para ações`

## Task 4: teclas de volume

**Arquivos:** `internal/tui/volume.go`, `volume_test.go`, `model.go`, `model_test.go`, `view.go`, `view_test.go`, `cmd/knob/main.go`, `main_test.go`

**Consome:** `audio.ChangeVolume`, `fitDelta`, `volumeChange` e `regions.actions`

**Produz:** `Actions`, `New(updates, actions)` e `audioSystem`

Os testes usam um `Actions` falso, que registra as chamadas e devolve o erro definido, e um canal de atualizações fechado, para que a espera termine sem mensagem. Uma função auxiliar executa o `tea.Cmd` devolvido, abre `tea.BatchMsg` e devolve as mensagens.

- [ ] Trocar `New(noUpdates)` por `New(noUpdates, Actions{})` nos testes atuais, sem mudar o que eles esperam.
- [ ] Escrever `TestVolumeKeys`, com o dispositivo selecionado em 50%:
  - `l` pede `+5` e `h` pede `-5`, com o ID da saída selecionada e, em `Inputs`, o da entrada;
  - a tela continua em `50%` depois do comando e muda para `55%` só com a lista nova;
  - a partir de 148%, `l` pede `+2`; a partir de 150% e 160%, `l` não pede nada.
- [ ] Escrever `TestVolumeHeldKey`:
  - quatro `l` seguidos pedem `+5`; depois do comando e da lista com 55%, pedem `+15`;
  - a lista que chega antes do fim do comando também libera o resto;
  - uma lista com o mesmo volume, por outra mudança, não libera o resto;
  - o resto é recalculado: em 140%, com `l l l` e a confirmação em 147%, o segundo pedido é `+3`;
  - sem lista nova, o resto é enviado 1 segundo depois do fim do comando (`synctest`);
  - um `volumeExpiredMsg` de uma alteração anterior não faz nada.
- [ ] Escrever `TestVolumeChangeFollowsDevice`:
  - `l l`, `j` e a confirmação: o resto vai para o primeiro dispositivo;
  - `l l`, `Tab` e a confirmação: idem;
  - `l`, `j`, `l`: cada dispositivo recebe o seu `+5`, sem esperar o outro;
  - `l l` e uma lista sem o dispositivo: nenhum outro pedido, e o fim do comando é ignorado.
- [ ] Escrever `TestVolumeUnavailable`: `h` e `l` não pedem nada, e a linha de ações fica vazia, durante o carregamento, na tela de falha, com `Updates paused`, em uma aba vazia, em 59×15 e com volume desconhecido. No caso normal, a linha mostra `h/l volume` em `Outputs` e `h/l gain` em `Inputs`. Uma falha de atualização depois de `l l` descarta o resto.
- [ ] Escrever `TestVolumeFailure`:
  - com `ErrToolNotFound`, `ErrRefused` e `ErrTimeout`, a primeira linha mostra `Could not change volume: ` e a causa, na cor Erro, e a lista continua;
  - o texto `Could not change volume: audio tool not found: pactl` cabe inteiro em 60 colunas;
  - uma causa longa, com quebra de linha e sequência de controle, é limpa e cortada com `…` em 60 colunas;
  - depois de `l l` e da falha, nenhum outro pedido é feito;
  - `j` limpa o aviso e move a seleção, e `l` limpa o aviso e pede de novo;
  - com `Updates paused`, só esse aviso aparece.
- [ ] Rodar `go test ./internal/tui` e confirmar que os cenários novos falham.
- [ ] Implementar as mensagens em `volume.go`, as teclas em `model.go` e o aviso e a linha de ações em `view.go`. `received` passa a devolver também um `tea.Cmd`, unido a `nextUpdate` com `tea.Batch`. Percorrer os dispositivos em ordem de ID.
- [ ] Adaptar `cmd/knob`: `run` recebe `audioSystem`, e `main` liga `audio.ChangeVolume` com `context.Background()`. Os testes atuais passam `audioSystem{watch: noUpdates}`.
- [ ] Rodar `go test -race ./...` e confirmar que passa.
- [ ] Commit: `feat: Muda volume e ganho com h e l`

## Task 5: encerramento

**Arquivos:** `cmd/knob/changes.go`, `changes_test.go`, `main.go`, `main_test.go`

**Consome:** `audioSystem`

**Produz:** `changes`

- [ ] Escrever `TestChanges`, com `synctest`:
  - `do` executa a alteração e devolve o erro dela;
  - `close` não retorna enquanto uma alteração está em andamento, e retorna quando ela termina;
  - depois de `close`, `do` devolve erro sem executar a alteração.
- [ ] Escrever `TestRunWaitsForChange`, com `tea.WithWindowSize(80, 24)` e a entrada por `io.Pipe`:
  - um `tea.WithFilter` avisa quando o `tea.WindowSizeMsg` chega, porque o Bubble Tea o envia em paralelo, sem ordem garantida;
  - o `watch` falso envia a mesma lista duas vezes por um canal sem buffer. O segundo envio aceito mostra que a primeira lista foi tratada. Só depois dos dois sinais o teste escreve `l`;
  - o `changeVolume` falso avisa que começou, espera o cancelamento do `watch` e marca que terminou;
  - depois do aviso, o teste escreve `q`. `run` devolve 0, e a marca está ligada.
- [ ] Rodar `go test ./cmd/knob` e confirmar a falha por `changes` não existir.
- [ ] Implementar `changes`. Em `run`, passar as alterações por `do` e, depois que o canal do `watch` fechar, chamar `close`.
- [ ] Rodar `go test -race ./cmd/knob` e confirmar que passa.
- [ ] Commit: `feat: Espera a alteração em andamento ao sair`

## Task 6: verificação e conclusão

**Arquivos:** `README.md`, `docs/architecture/overview.md`, `audio.md`, `tui.md`, `status.md`

- [ ] Atualizar o `README.md`: `h`/`l`, limite de 150%, aviso de falha e o requisito do `pactl` com o `pipewire-pulse`, sem o qual só as ações falham.
- [ ] Atualizar a arquitetura: `overview.md` com o `pactl`, no lugar de "somente leitura"; `audio.md` com `ChangeVolume`, o prazo e `ErrRefused`; `tui.md` com o rodapé, as teclas, a alteração em andamento e a falha.
- [ ] Rodar `make check` e confirmar o código 0. Conferir com `go doc -all ./internal/audio` que nada exportado cita o backend (CA-009).
- [ ] Rodar `make build` e abrir `./knob` com um `PATH` que tenha só o `pw-dump`: a lista aparece, e `l` mostra a falha, sem alterar o áudio.
- [ ] Pedir autorização para o CA-008, dizendo quais dispositivos serão usados. Só com ela:
  - anotar volume por canal, mudo e padrão com `pactl get-sink-volume`, `get-source-volume`, `get-sink-mute`, `get-source-mute`, `get-default-sink` e `get-default-source`;
  - testar toques, tecla segurada, 0%, 150% e canais com volumes diferentes. Usar uma saída sem som tocando, nunca o fone em uso;
  - confirmar que balanço, mudo e padrão foram mantidos;
  - restaurar os valores brutos por canal e conferir com o anotado.
- [ ] Sair com `q` logo depois de `l` e confirmar com `pgrep -a pactl` e `pgrep -a pw-dump` que nada sobrou.
- [ ] Escrever `status.md` com os critérios atendidos, desvios e pendências. Sem autorização, registrar o CA-008 como não verificado.
- [ ] Commit: `docs: Conclui volume e ganho`
