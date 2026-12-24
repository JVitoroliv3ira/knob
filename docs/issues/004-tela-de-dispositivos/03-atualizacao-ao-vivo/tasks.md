# Tasks: atualização ao vivo

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados, depois de `make lint` passar. As assinaturas estão em [Interfaces internas](plan.md#interfaces-internas), e os tempos, em [Decisões](plan.md#decisões).

## Task 1: estado com mudanças

**Arquivos:** `internal/audio/pipewire_state.go`, `pipewire_state_test.go`, `pipewire_decode.go`, `pipewire_decode_test.go`, `testdata/pw-monitor.json`

**Produz:** `decodeBatch`, `decodeObjects`, `objectState`, `apply` e `endpoints`

- [x] Confirmar que a 02 está concluída e que `list`, `status` e `New` são como no plano dela. Se não forem, atualizar o plano da 03 antes de seguir.
- [x] Capturar uma sequência real com `pw-dump --monitor --no-colors`, gravada fora do repositório. Pedir ao usuário que, durante a captura, mude volume, mudo e padrão, troque a porta e conecte e remova um aparelho. O agente não altera o áudio. (Captura de 331 lotes feita com o usuário; a remoção de aparelho não foi feita.)
- [x] Confirmar na captura que cada mudança traz o objeto inteiro, inclusive `params` e todas as entradas de `metadata`. Se não trouxer, parar e atualizar o plano. Resultado: nós e dispositivos vieram inteiros; a metadata `default` veio parcial (uma entrada por lote). O plano foi atualizado: `apply` mescla a metadata por chave.
- [x] Criar `testdata/pw-monitor.json` com a sequência reduzida: a lista inicial e um lote por mudança, com endereços e nomes pessoais trocados.
- [x] Separar `decodeDump` em `decodeBatch` e `decodeObjects`, movendo `decodeDump` para o arquivo de testes. Rodar `go test ./internal/audio` e confirmar que os testes atuais passam sem mudar os cenários.
- [x] Escrever `TestObjectStateSequence`: aplica os lotes da captura em ordem e, após cada um, compara os dispositivos esperados (volume, mudo, padrão, porta, conectado e removido). Os checkpoints cobrem volume e padrão; conexão e remoção não foram capturadas.
- [x] Escrever `TestObjectStateApply`, verificando também o retorno `changed`:

| Cenário | Resultado | `changed` |
| --- | --- | --- |
| `Client` novo e removido | Lista igual | `false` |
| `{"id": N, "info": null}` de uma saída | Saída removida | `true` |
| `id` de uma saída removida reutilizado por outra | Só a nova | `true` |
| `id` de uma saída passa a ser de um `Client`, sem aviso de remoção | Saída removida | `true` |
| Lote com só a entrada `default.audio.sink` | Padrão de entrada (`default.audio.source`) continua o mesmo | `true` |
| Todos os dispositivos removidos | Lista vazia, sem erro | `true` |
| Dois `Node` com o mesmo `node.name` | `ErrInvalidResponse` | `true` |
| Lote seguinte remove o repetido | Lista válida | `true` |

- [x] Rodar `go test ./internal/audio` e confirmar a falha por `objectState` não existir.
- [x] Implementar `pipewire_state.go`.
- [x] Rodar `go test ./internal/audio` e confirmar que passa.
- [ ] Commit: `feat: Aplica mudanças ao estado do áudio`

## Task 2: processo aberto

**Arquivos:** `internal/audio/pipewire.go`, `pipewire_test.go`

**Produz:** `streamCommand`. `streamPipeWire` fica com a task 3, a primeira a usá-la, para não deixar código sem uso no commit.

- [x] Escrever `TestStreamCommand`, com scripts criados por `writeScript`:

| Cenário | Lotes | Erro |
| --- | --- | --- |
| Escreve `[1]` e `[2,3]` e sai com 0 | `[1]`, `[2,3]` | `ErrServiceUnavailable` |
| Escreve um array em várias linhas | Um lote | `ErrServiceUnavailable` |
| Escreve `can't connect` em stderr e sai com 255 | Nenhum | `ErrServiceUnavailable`, com a causa |
| Escreve `[1]` e depois `x` | `[1]` | `ErrInvalidResponse` |
| Comando inexistente | Nenhum | `ErrToolNotFound`, com o nome |
| Contexto já cancelado | Nenhum | `context.Canceled` |

- [x] Escrever `TestStreamCommandStops`: o script grava seu PID em um arquivo, escreve `[1]` e `[2` e executa `exec sleep 60`. Depois do primeiro lote, o teste cancela o contexto. O erro é `context.Canceled`, e `syscall.Kill(pid, 0)` devolve `ESRCH` assim que `streamCommand` retorna.
- [x] Escrever `TestStreamCommandStopsWhileBlocked`: ninguém lê `batches`, e o cancelamento ainda encerra a função.
- [x] Rodar `go test ./internal/audio` e confirmar a falha por `streamCommand` não existir.
- [x] Implementar `streamCommand`, reusando `commandError` e `waitDelay`. Um JSON inválido encerra o processo antes de retornar. O cancelamento tem prioridade sobre qualquer outra falha.
- [x] Rodar `go test -race ./internal/audio` e confirmar que passa.
- [ ] Commit: `feat: Acompanha as mudanças do PipeWire`

## Task 3: `Watch`

**Arquivos:** `internal/audio/watch.go`, `watch_test.go`

**Consome:** `objectState`, `decodeBatch`, `finishDevices` e `streamCommand`

**Produz:** `Update`, `Watch(ctx context.Context, lang language.Tag) <-chan Update` e `streamPipeWire`, que fica em `pipewire.go` por ser o processo do PipeWire

Todos os testes usam `synctest` e um `streamFunc` falso, que envia lotes em momentos definidos e conta quantas vezes foi aberto.

- [x] Escrever `TestWatchUpdates`:
  - a primeira lista chega 100 ms após o primeiro lote, com nomes e ordem de `finishDevices`;
  - três volumes em 50 ms geram uma só atualização, com o último;
  - volumes a cada 30 ms por 1 segundo geram atualizações durante a sequência, e a última traz o último volume;
  - um lote só com `Client` e um lote que repete o mesmo estado não geram atualização;
  - sem leitura do canal, três mudanças espaçadas deixam só a mais nova para ler.
- [x] Escrever `TestWatchTransientState`: um nome repetido corrigido após 500 ms não gera falha. Sem correção, `ErrInvalidResponse` chega 1 segundo depois da interpretação que falhou.
- [x] Escrever `TestWatchFailures`:
  - sem nenhum lote, `ErrTimeout` chega em 4 segundos;
  - uma hora de silêncio depois da primeira lista não gera atualização nem abre outro processo;
  - um lote `{}` gera `ErrInvalidResponse` na hora;
  - cada falha da `stream` é entregue com `Devices` nil, e a próxima abertura ocorre 2 segundos depois;
  - duas falhas seguidas com causas diferentes entregam as duas;
  - depois da recuperação, a lista é enviada mesmo que seja igual à anterior, sem objetos da sessão que caiu.
- [x] Escrever `TestWatchStops`: o canal fecha após o cancelamento durante a primeira lista, com lista entregue, sem leitura do canal e durante a espera de 2 segundos. Ele só fecha depois que a `stream` retorna, e nenhuma falha é entregue por causa do cancelamento.
- [x] Rodar `go test ./internal/audio` e confirmar a falha por `watch` não existir.
- [x] Implementar `watch.go`, com uma função para o ciclo de tentativas e outra para uma sessão.
- [x] Rodar `go test -race ./internal/audio` e confirmar que passa.
- [x] Commit: `feat: Informa mudanças nos dispositivos de áudio`

## Task 4: tela ao vivo

**Arquivos:** `internal/tui/list.go`, `model.go`, `view.go` e seus testes, `cmd/knob/main.go`, `cmd/knob/main_test.go`, `internal/audio/discovery.go`, `discovery_test.go`, `pipewire.go`, `pipewire_test.go`

**Consome:** `audio.Update` e `audio.Watch`

**Produz:** `New(updates <-chan audio.Update) tea.Model` e `run(stderr, watch, opts...)`

- [x] Escrever `TestListUpdated`, com IDs `a` a `d`:

| Antes | Selecionado | Depois | Selecionado |
| --- | --- | --- | --- |
| `a b c` | `b` | `c b a` | `b` |
| `a b c` | `b` | `a c` | `c` |
| `a b c` | `c` | `a b` | `b` |
| `a b c` | `b` | vazia | nenhum |
| vazia | nenhum | `a b`, com `b` padrão | `b` |
| `a b` | `a` | `a b`, com `b` virando padrão | `a` |

- [x] Adaptar os testes da 02 à nova assinatura de `New`, trocando `devicesMsg` por `updateMsg`, sem mudar o comportamento esperado.
- [x] Escrever `TestLiveUpdates`:
  - cada `updateMsg` devolve um comando que lê o próximo item, e um canal fechado encerra a leitura sem mensagem;
  - uma mudança de volume aparece na tela;
  - uma entrada conectada com `Outputs` ativa muda a contagem de `Inputs`;
  - uma mudança recebida em 59×15 aparece ao voltar para 60×15, com a seleção mantida.
- [x] Escrever `TestInterruption`:
  - falha com lista na tela: a lista continua, `j` funciona, e a primeira linha mostra `Knob` e `Updates paused · reconnecting…`, dentro de 60 colunas;
  - falha com as duas abas vazias também mantém a tela e mostra o aviso;
  - uma nova lista remove o aviso;
  - falha ao abrir mostra a tela de falha, outra causa troca o texto, e uma lista a substitui;
  - nenhuma dessas sequências volta a mostrar `Loading devices…`.
- [x] Verificar em `TestInterruption` que o aviso usa a cor Erro e que, sem cores, continua legível.
- [x] Trocar o `load` falso de `cmd/knob/main_test.go` por um `watch` falso. `TestRunCancelsLoad` vira `TestRunWaitsForWatch`: `run` só retorna depois que o canal fecha, com `q`, com `Ctrl+C` e com a falha de `failingReader`.
- [ ] Rodar `go test ./...` e confirmar que os cenários novos falham.
- [x] Implementar `updated`, a leitura do canal, o aviso e o encerramento. Ligar `audio.Watch` em `cmd/knob/main.go`.
- [x] Remover `ListDevices`, `listDevices`, `dumpPipeWire`, `runCommand` e os testes que só cobrem essas funções. Conferir antes que cada cenário removido tem equivalente nas tasks 2 e 3.
- [x] Rodar `go test -race ./...` e confirmar que passa.
- [ ] Commit: `feat: Atualiza a tela com as mudanças do sistema`

## Task 5: verificação e conclusão

**Arquivos:** `README.md`, `docs/architecture/overview.md`, `audio.md`, `tui.md`, `status.md`

- [x] Atualizar o `README.md`: a lista acompanha o sistema e se recupera sozinha.
- [x] Atualizar a arquitetura: `audio.md` com `Watch`, o estado e os tempos, no lugar de `ListDevices`; `overview.md` com o fluxo do sistema para a tela; `tui.md` com a leitura do canal, a seleção por ID e o aviso.
- [x] Rodar `make check` e confirmar o código 0. Conferir com `go doc -all ./internal/audio` que nada exportado cita o backend (CA-010).
- [x] Com `make build` e `./knob`, pedir ao usuário que mude volume, mudo e padrão em outro programa e conecte e remova um aparelho, confirmando que a tela acompanha em até 1 segundo (CA-007).
- [x] Deixar o Knob aberto por 1 minuto sem mudanças e confirmar que o PID do `pw-dump` é o mesmo e que não há outro (CA-009).
- [x] Sair com `q` e com `Ctrl+C` e confirmar com `pgrep -a pw-dump` que nada sobrou (CA-006).
- [x] Pedir autorização para reiniciar o serviço de áudio. Só com ela, anotar volumes, mudos e padrões, reiniciar, confirmar o aviso e a recuperação e conferir se o estado voltou ao anotado (CA-008). Sem autorização, registrar o critério como não verificado.
- [x] Escrever `status.md` com os critérios atendidos, desvios e pendências.
- [ ] Commit: `docs: Conclui atualização ao vivo`
