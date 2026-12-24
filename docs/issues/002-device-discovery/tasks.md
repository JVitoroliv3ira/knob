# Tasks: descoberta de dispositivos de áudio

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados. Todos os arquivos ficam em `internal/audio`, salvo indicação.

## Task 1: domínio, nomes e ordem

**Arquivos:** `device.go`, `discovery.go`, `discovery_test.go`

**Produz:**

- `Direction`, `Device` e os quatro erros do plano
- `type endpoint struct { device Device; port string }`, com `port` vazio quando desconhecida
- `finishDevices(endpoints []endpoint) []Device`

- [x] Escrever `TestFinishDevices`, orientado a tabela, comparando nomes, direções e IDs na ordem devolvida:

| Cenário | Entrada | Resultado |
| --- | --- | --- |
| Sem dispositivos | Lista vazia | Lista vazia, não `nil` |
| Saídas primeiro | Entrada `A`, saída `B` | `B`, `A` |
| Ordem por nome | Saídas `Fone`, `Caixa` | `Caixa`, `Fone` |
| Empate por ID | Saídas `Fone` sem porta, IDs `output:b` e `output:a` | `output:a`, `output:b`, ambas `Fone` |
| Nome repetido com porta | Saídas `Áudio interno`, portas `Fones` e `Alto-falantes` | `Áudio interno · Alto-falantes`, `Áudio interno · Fones` |
| Só um tem porta | Saídas `Fone`, portas vazia e `HDMI` | `Fone`, `Fone · HDMI` |
| Mesmo nome em tipos diferentes | Saída e entrada `Fone`, ambas com porta | `Fone`, `Fone` |

- [x] Rodar `go test ./internal/audio` e confirmar a falha por `finishDevices` não existir.
- [x] Implementar os tipos, os erros e `finishDevices`. A comparação de nomes repetidos usa os nomes originais, antes de acrescentar portas.
- [x] Rodar `go test ./internal/audio` e confirmar que passa.
- [x] Commit: `feat: Adiciona tipos e nomes dos dispositivos de áudio`

## Task 2: interpretação da resposta

**Arquivos:** `pipewire_decode.go`, `pipewire_decode_test.go`, `testdata/pw-dump.json`

**Consome:** `endpoint`, `Device` e `ErrInvalidResponse`

**Produz:** `decodeDump(data []byte) ([]endpoint, error)`

- [x] Criar `testdata/pw-dump.json` a partir de uma resposta real reduzida, com endereços e nomes pessoais trocados. Incluir placa interna com entrada e saída, HDMI, microfone USB, saída virtual sem aparelho, portas de monitor e um fluxo de aplicativo.
- [x] Escrever `TestDecodeDumpRealResponse`: aplica `finishDevices` ao resultado e compara os seis dados de cada dispositivo. Monitores e fluxos ficam de fora (CA-001).
- [x] Escrever `TestDecodeDumpName`: nome do aparelho com acento; aparelho ausente, vazio ou `(null)` usa `node.description`; sem os dois, usa `node.name`.
- [x] Escrever `TestDecodeDumpVolume`, com `channelVolumes` e resultado:

| Cenário | Canais | Volume |
| --- | --- | --- |
| Escala do sistema | `[0.063997, 0.063997]` | 40 |
| Acima de 100% | `[1.273437]` | 108 |
| Canais diferentes | `[0.063997, 1.0]` | 100 |
| Zero | `[0, 0]` | 0 |
| Mudo mantém o volume | `[0.203532]`, `mute: true` | 59 |
| Ausente, vazio, negativo ou texto | n/a, `[]`, `[-1]`, `"x"` | Desconhecido |

- [x] Escrever `TestDecodeDumpMuted`: `true`, `false`, e desconhecido para campo ausente ou texto.
- [x] Escrever `TestDecodeDumpDefault`, com uma saída e uma entrada na resposta:

| Metadados | Saída | Entrada |
| --- | --- | --- |
| Os dois padrões na lista | `true` | `true` |
| Nome fora da lista | `false` | `true` |
| `default.audio.source` com o nome da saída (monitor) | `true` | `false` |
| Objeto `default` sem a chave da saída | `false` | `true` |
| Valor da saída ilegível | Desconhecido | `true` |
| Sem o objeto `default` | Desconhecido | Desconhecido |

- [x] Escrever `TestDecodeDumpClasses`: cada `media.class` do plano gera as direções esperadas, e `Audio/Duplex` gera dois IDs diferentes.
- [x] Escrever `TestDecodeDumpInvalid`, verificando `ErrInvalidResponse` e lista `nil`: vazio, `null`, objeto no lugar da lista, JSON cortado, dispositivo sem `node.name` e `node.name` repetido na mesma direção.
- [x] Escrever `TestDecodeDumpIgnoresUnrelated`: `[]` devolve lista vazia sem erro, e um objeto de outro tipo com `info` em formato inesperado não afeta os demais.
- [x] Rodar `go test ./internal/audio` e confirmar a falha por `decodeDump` não existir.
- [x] Implementar `decodeDump`. Interpretar `info` só nos tipos usados, e os campos opcionais um a um, para que um valor ilegível não invalide a resposta.
- [x] Rodar `go test ./internal/audio` e confirmar que passa.
- [x] Commit: `feat: Interpreta dispositivos do PipeWire`

## Task 3: execução e consulta

**Arquivos:** `pipewire.go`, `pipewire_test.go`, `discovery.go`, `discovery_test.go`

**Consome:** `decodeDump` e `finishDevices`

**Produz:**

- `runCommand(ctx context.Context, name string, args ...string) ([]byte, error)`
- `dumpPipeWire(ctx context.Context) ([]byte, error)`, que executa `pw-dump --no-colors`
- `listDevices(ctx context.Context, query func(context.Context) ([]byte, error)) ([]Device, error)`
- `ListDevices(ctx context.Context) ([]Device, error)`

- [x] Escrever `TestRunCommand`, com scripts `#!/bin/sh` criados em `t.TempDir()`:

| Cenário | Resultado |
| --- | --- |
| Escreve `ok` e sai com 0 | `ok` |
| Escreve `can't connect` em stderr e sai com 255 | `ErrServiceUnavailable`, com `can't connect` na mensagem |
| Comando inexistente | `ErrToolNotFound`, com o nome do comando na mensagem |
| Contexto já cancelado | `context.Canceled` |

- [x] Escrever `TestListDevices`, com uma `query` falsa: resposta válida, `[]` sem erro, resposta inválida e erro da `query` preservado. Toda falha devolve lista `nil`.
- [x] Escrever `TestListDevicesStops` com `testing/synctest` e uma `query` que só termina com o contexto: sem ação do chamador, `ErrTimeout` após 4 segundos simulados; com cancelamento, `context.Canceled`.
- [x] Rodar `go test ./internal/audio` e confirmar a falha por `runCommand` e `listDevices` não existirem.
- [x] Implementar as quatro funções. `runCommand` usa `exec.CommandContext` com `WaitDelay` de 1 segundo e verifica o contexto antes de classificar a falha. `listDevices` aplica o limite de 4 segundos e converte `context.DeadlineExceeded` em `ErrTimeout`.
- [x] Rodar `go test ./...` e confirmar que passa.
- [x] Commit: `feat: Adiciona consulta de dispositivos de áudio`

## Task 4: verificação e conclusão

**Arquivos:** `docs/architecture/overview.md`, `docs/architecture/audio.md`, `status.md`

- [x] Criar um programa temporário em `cmd/` que imprime o resultado de `ListDevices`, executá-lo, comparar com `wpctl status` e `pactl list` e apagá-lo sem commitar (CA-006).
- [x] Executar o mesmo programa com `LC_ALL=C` e confirmar os acentos (RF-007).
- [x] Executar o binário com `PATH` vazio e, depois, com `XDG_RUNTIME_DIR` inexistente, e confirmar `ErrToolNotFound` e `ErrServiceUnavailable`.
- [x] Conferir com `go doc -all ./internal/audio` que nada exportado cita o PipeWire (CA-008).
- [x] Atualizar os dois documentos de arquitetura, conforme o plano.
- [x] Rodar `make check` (CA-007) e confirmar com `git status` que o programa temporário não ficou no repositório.
- [x] Escrever `status.md` com os critérios atendidos, desvios e pendências.
- [x] Commit: `docs: Conclui descoberta de dispositivos de áudio`
