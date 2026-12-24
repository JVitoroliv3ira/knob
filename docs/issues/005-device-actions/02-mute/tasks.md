# Tasks: mudo

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados, depois de `make lint` passar. As assinaturas estão em [Interfaces internas](plan.md#interfaces-internas), e as regras, em [Decisões](plan.md#decisões).

## Task 1: comando de mudo

**Arquivos:** `internal/audio/control.go`, `control_test.go`, `pactl.go`

**Consome:** `parseDeviceID`, `runControl` e o `pactl` falso dos testes da 01

**Produz:** `SetMuted`

- [x] Confirmar que a 01 está concluída e que `Actions`, `audioSystem`, `runControl` e `confirmWait` são como no plano dela. Conferir a spec da 02 contra o resultado. Se algo divergir, atualizar a spec ou este plano antes de seguir.
- [x] Escrever `TestSetMuted`:

| ID | Mudo | Argumentos |
| --- | --- | --- |
| `output:spk` | `true` | `--`, `set-sink-mute`, `spk`, `1` |
| `output:spk` | `false` | `--`, `set-sink-mute`, `spk`, `0` |
| `input:mic` | `true` | `--`, `set-source-mute`, `mic`, `1` |

  Um ID inválido devolve erro sem executar o `pactl`, e o `pactl` ausente devolve `ErrToolNotFound`.
- [x] Rodar `go test ./internal/audio` e confirmar a falha por `SetMuted` não existir.
- [x] Implementar.
- [x] Rodar `go test -race ./internal/audio` e confirmar que passa.
- [x] Commit: `feat: Altera o mudo de um dispositivo`

## Task 2: tecla de mudo

**Arquivos:** `internal/tui/mute.go`, `mute_test.go`, `model.go`, `view.go`, `volume_test.go`, `cmd/knob/main.go`

**Consome:** `audio.SetMuted` e as funções auxiliares de teste da 01

**Produz:** `muteChange`, `Actions.SetMuted`, `action` e `actionFailure`

- [x] Trocar `actionErr` por `actionFailure`, sem mudar o texto da falha de volume. Rodar `go test ./internal/tui` e confirmar que os testes da 01 continuam passando.
- [x] Escrever `TestMuteKey`:
  - `m` em um dispositivo com som pede `true`, e em um mudo, `false`, com o ID da saída e, em `Inputs`, o da entrada;
  - a tela só mostra `muted` com a lista nova.
- [x] Escrever `TestMuteRepeatedKeys`, partindo de um dispositivo com som:

| Sequência | Pedidos |
| --- | --- |
| `m m`, fim do comando | `true`, `false` |
| `m m m`, fim do comando | `true` |
| `m`, fim do comando, `m` com a tela velha | `true`, `false` |
| `m`, fim do comando, lista com mudo, `m` | `true`, `false` |
| `m`, lista com mudo, fim do comando, `m` | `true`, `false` |
| `m`, fim do comando, 1 segundo sem lista nova, `m` | `true`, `true` |

  A última linha usa `synctest`: depois do prazo, `m` volta a partir do estado da tela.
- [x] Escrever `TestMuteFollowsDevice`: `m m`, `j` ou `Tab`, e o fim do comando enviam o segundo pedido ao primeiro dispositivo. Com `m m` e uma lista sem o dispositivo, nenhum outro pedido é feito.
- [x] Escrever `TestMuteWithVolume`:
  - `l m` pede `+5` e `true` na hora, sem que um espere o outro;
  - com `l l m`, uma lista em que só o mudo mudou não libera o resto do volume;
  - com `l m m`, o fim do comando de volume não envia o segundo pedido de mudo.
- [x] Escrever `TestMuteUnavailable`: `m` não pede nada durante o carregamento, na tela de falha, com `Updates paused`, em uma aba vazia, em 59×15 e com mudo desconhecido.
- [x] Escrever `TestActionsLine`:

| Volume | Mudo | `Outputs` | `Inputs` |
| --- | --- | --- | --- |
| Conhecido | Conhecido | `h/l volume · m mute` | `h/l gain · m mute` |
| Conhecido | Desconhecido | `h/l volume` | `h/l gain` |
| Desconhecido | Conhecido | `m mute` | `m mute` |
| Desconhecido | Desconhecido | vazia | vazia |

  Com o dispositivo já mudo, o texto continua `m mute`.
- [x] Escrever `TestMuteFailure`:
  - com `ErrToolNotFound`, `ErrRefused` e `ErrTimeout`, a primeira linha mostra `Could not mute: ` ou `Could not unmute: `, conforme o pedido, e a causa;
  - `m m` seguido de falha não faz outro pedido;
  - uma falha de mudo substitui a de volume, e a próxima tecla limpa o aviso.
- [x] Rodar `go test ./internal/tui` e confirmar que os cenários novos falham.
- [x] Implementar `mute.go`, a tecla `m` e a linha de ações. Ligar `audio.SetMuted` em `cmd/knob`, passando por `changes.do` como o volume.
- [x] Rodar `go test -race ./...` e confirmar que passa.
- [x] Commit: `feat: Silencia e reativa com m`

## Task 3: verificação e conclusão

**Arquivos:** `README.md`, `docs/architecture/audio.md`, `tui.md`, `status.md`

- [ ] Atualizar o `README.md` e a arquitetura com `m`, `SetMuted` e a alteração de mudo em andamento.
- [ ] Rodar `make check` e confirmar o código 0. Conferir com `go doc -all ./internal/audio` que nada exportado cita o backend (CA-008).
- [ ] Pedir autorização para o CA-007, dizendo quais dispositivos serão usados. Só com ela:
  - anotar mudo, volume por canal e padrão;
  - silenciar e reativar uma saída e uma entrada, com um e com dois toques rápidos;
  - mudar o volume de um dispositivo mudo e confirmar que ele continua mudo;
  - confirmar que volume, balanço e padrão foram mantidos, restaurar e conferir com o anotado.
- [ ] Escrever `status.md` com os critérios atendidos, desvios e pendências. Sem autorização, registrar o CA-007 como não verificado.
- [ ] Commit: `docs: Conclui mudo`
