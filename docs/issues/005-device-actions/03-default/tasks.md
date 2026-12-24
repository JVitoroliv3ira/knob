# Tasks: dispositivo padrão

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados, depois de `make lint` passar. As assinaturas estão em [Interfaces internas](plan.md#interfaces-internas), e as regras, em [Decisões](plan.md#decisões).

## Task 1: comando do padrão

**Arquivos:** `internal/audio/control.go`, `control_test.go`, `pactl.go`

**Consome:** `parseDeviceID`, `runControl` e o `pactl` falso dos testes da 01

**Produz:** `SetDefault`

- [x] Confirmar que a 01 e a 02 estão concluídas e que `Actions`, `audioSystem`, `muteChange` e `actionFailure` são como nos planos delas. Conferir a spec da 03 contra o resultado. Se algo divergir, atualizar a spec ou este plano antes de seguir.
- [x] Escrever `TestSetDefault`:

| ID | Argumentos |
| --- | --- |
| `output:spk` | `--`, `set-default-sink`, `spk` |
| `input:bluez_input.F4:9D` | `--`, `set-default-source`, `bluez_input.F4:9D` |

  Um ID inválido devolve erro sem executar o `pactl`, e o `pactl` ausente devolve `ErrToolNotFound`.
- [x] Rodar `go test ./internal/audio` e confirmar a falha por `SetDefault` não existir.
- [x] Implementar.
- [x] Rodar `go test -race ./internal/audio` e confirmar que passa.
- [x] Commit: `feat: Define o dispositivo padrão do sistema`

## Task 2: pedido comum

**Arquivos:** `internal/tui/request.go`, `mute.go`

**Consome:** `muteChange`

**Produz:** `request[T]`

- [x] Rodar `go test ./internal/tui` e confirmar que passa antes de mover o código.
- [x] Extrair de `mute.go` para `request.go` as regras que não dependem do mudo: inverter ou trocar o desejado, decidir o próximo envio no fim do comando e reconhecer a confirmação. `muteChange` dá lugar a `request[bool]`.
- [x] Rodar `go test -race ./internal/tui` e confirmar que passa, sem mudar nenhum teste.
- [x] Commit: `refactor: Separa o pedido em andamento do mudo`

## Task 3: tecla do padrão

**Arquivos:** `internal/tui/default.go`, `default_test.go`, `model.go`, `view.go`, `mute_test.go`, `cmd/knob/main.go`

**Consome:** `audio.SetDefault`, `request[T]` e as funções auxiliares de teste da 01

**Produz:** `Actions.SetDefault` e `actionDefault`

Os cenários usam as saídas A, padrão, B e C, e as entradas X, padrão, e Y.

- [ ] Escrever `TestDefaultKey`:
  - `d` em B pede B, e `d` em Y pede Y, sem outro pedido para a outra direção;
  - a marca `default` continua em A até a lista nova, e passa para B com ela;
  - a seleção continua em B, e a ordem não muda;
  - `d` em A não pede nada;
  - com `Default` desconhecido, `d` pede o selecionado.
- [ ] Escrever `TestDefaultRepeatedKeys`:

| Sequência em `Outputs` | Pedidos |
| --- | --- |
| `d` em B, `d` em C, fim do comando | B, C |
| `d` em B, `d` em C, `d` em B, fim do comando | B |
| `d` em B, `d` em A, fim do comando | B, A |
| `d` em B, fim do comando, `d` em A com a tela velha | B, A |
| `d` em B, `d` em B | B |
| `d` em B, fim do comando, lista ainda com A, 1 segundo, `d` em B | B, B |

  A última linha usa `synctest` e cobre o sistema que mantém outro padrão. Nenhuma falha aparece.
- [ ] Escrever `TestDefaultFollowsDevice`:
  - `d` em B, `Tab`, `d` em Y: as duas direções são pedidas na hora;
  - `d` em B, `d` em C, lista sem C, fim do comando: nenhum outro pedido;
  - `d` em B, lista sem B: a alteração some, e `d` em C pede C na hora;
  - `d` em B, `d` em C, lista sem B, fim do comando: pede C.
- [ ] Escrever `TestDefaultUnavailable`: `d` não pede nada durante o carregamento, na tela de falha, com `Updates paused`, em uma aba vazia e em 59×15.
- [ ] Ampliar `TestActionsLine`:

| Selecionado | Linha em `Outputs` |
| --- | --- |
| Não é o padrão | `h/l volume · m mute · d default` |
| É o padrão | `h/l volume · m mute` |
| Padrão desconhecido | `h/l volume · m mute · d default` |
| B, logo depois de `d` | `h/l volume · m mute` |
| Volume e mudo desconhecidos, não é o padrão | `d default` |

  A linha completa cabe em 60 colunas, também com `h/l gain`.
- [ ] Escrever `TestDefaultFailure`: com `ErrToolNotFound`, `ErrRefused` e `ErrTimeout`, a primeira linha mostra `Could not set default: ` e a causa. `d` em B, `d` em C e uma falha não geram outro pedido, e a próxima tecla limpa o aviso.
- [ ] Rodar `go test ./internal/tui` e confirmar que os cenários novos falham.
- [ ] Implementar `default.go`, a tecla `d` e a linha de ações. Ligar `audio.SetDefault` em `cmd/knob`, passando por `changes.do`.
- [ ] Rodar `go test -race ./...` e confirmar que passa.
- [ ] Commit: `feat: Define o dispositivo padrão com d`

## Task 4: verificação e conclusão

**Arquivos:** `README.md`, `docs/architecture/audio.md`, `tui.md`, `status.md`

- [ ] Atualizar o `README.md` e a arquitetura com `d`, `SetDefault` e `request[T]`.
- [ ] Rodar `make check` e confirmar o código 0. Conferir com `go doc -all ./internal/audio` que nada exportado cita o backend (CA-007).
- [ ] Pedir autorização para o CA-006, avisando que o som dos programas abertos pode mudar de aparelho. Só com ela:
  - anotar a saída de `pw-metadata -n default`, inclusive quais chaves `default.configured.audio.*` existem, e os volumes e mudos;
  - trocar a saída e a entrada padrão, fechar o Knob e confirmar com `pactl get-default-sink` e `get-default-source` que a escolha continua;
  - confirmar que volumes e mudos foram mantidos;
  - restaurar cada direção pela preferência anotada. Se não havia preferência, usar `pactl set-default-sink @NONE@` ou `pactl set-default-source @NONE@`;
  - conferir de novo com `pw-metadata -n default`.
- [ ] Escrever `status.md` com os critérios atendidos, desvios e pendências. Sem autorização, registrar o CA-006 como não verificado.
- [ ] Commit: `docs: Conclui dispositivo padrão`
