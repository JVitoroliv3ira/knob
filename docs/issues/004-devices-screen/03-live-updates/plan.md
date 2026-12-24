# Plano: atualização ao vivo

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** manter a tela igual ao estado do sistema enquanto o Knob está aberto e recuperar a comunicação sozinho quando ela cair.

**Pré-requisito:** a [subentrega 02](../02-device-list/plan.md) concluída. Este plano foi escrito antes do código dela e usa as interfaces lá definidas. Se a implementação divergir, atualize este plano antes da task 1.

## Abordagem

`audio.Watch` mantém um `pw-dump --monitor` aberto e devolve um canal de atualizações. Cada uma traz a lista completa ou uma falha. A função junta as mudanças ao estado, agrupa as que chegam próximas, descarta as que não alteram a lista e reabre o processo quando ele cai.

A interface lê o canal com um `tea.Cmd`, um item por vez, e pede o próximo a cada mensagem. Ela só decide como mostrar a lista e as falhas.

    pw-dump --monitor -> streamCommand -> objectState -> finishDevices -> canal -> interface

Alternativas descartadas:

- **Usar o aviso só para refazer a consulta:** cada consulta nossa gera novos avisos, e o ciclo só pararia com um filtro quase igual ao estado mantido aqui.
- **`pactl subscribe`:** só diz que algo mudou, exige nova consulta e acrescenta outra ferramenta.
- **`Program.Send` a partir da camada de áudio:** pode bloquear se a interface falhar ao abrir, e contraria a regra de a TUI falar com o áudio por `tea.Cmd`.
- **Novas tentativas na interface:** misturaria tempo e processo com tela. Em `Watch`, tudo é testado com tempo simulado.

## Formato verificado

Verificado no `pw-dump` 1.6.9, em somente leitura:

| Situação | Comportamento |
| --- | --- |
| Abertura | Um array com todos os objetos, em cerca de 50 ms |
| Mudança | Um novo array só com os objetos alterados, logo em seguida |
| Remoção | `{"id": 100, "info": null}`, sem `type` |
| Número de um removido | Reutilizado por outro objeto |
| Servidor ausente | Código 255 e a causa em stderr |
| Mudança de nó ou dispositivo | Objeto inteiro, com `params` e `props` (captura da task 1) |
| Mudança de metadata | Só as entradas alteradas, sem as demais (captura da task 1) |

A captura feita com o usuário (volume, mudo, padrão de saída, porta, conexão e remoção de aparelho) confirmou que nós e dispositivos chegam inteiros, mas que o objeto `default` da metadata traz **só a entrada alterada**. Por isso o `apply` precisa mesclar a metadata por chave, e não trocá-la inteira.

## Arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `internal/audio/watch.go` | Novo. `Update`, `Watch`, agrupamento, tempos e novas tentativas |
| `internal/audio/pipewire_state.go` | Novo. Objetos por `id`, com as mudanças aplicadas |
| `internal/audio/pipewire.go` | Processo aberto, no lugar da consulta única |
| `internal/audio/pipewire_decode.go` | Separar a leitura do JSON da interpretação dos objetos |
| `internal/audio/discovery.go` | Só nomes repetidos e ordem. `ListDevices` sai |
| `internal/audio/testdata/pw-monitor.json` | Novo. Sequência real reduzida, sem endereços nem nomes pessoais |
| `internal/tui/list.go`, `model.go`, `view.go` | Seleção por ID, leitura do canal e aviso de interrupção |
| `cmd/knob/main.go` | Abrir, cancelar e esperar o acompanhamento |
| `README.md`, `docs/architecture/*.md` | Fluxo ao vivo, falhas e encerramento |

## Interface pública de `internal/audio`

    // Update is the current device list or the failure that prevents reading it.
    type Update struct {
        Devices []Device
        Err     error
    }

    // Watch reports the devices now and after every change, until ctx ends.
    // The channel closes only after everything Watch started has stopped.
    func Watch(ctx context.Context, lang language.Tag) <-chan Update

`ListDevices` é removida, junto com `listDevices`, `dumpPipeWire` e `runCommand`: sem uso, seriam código morto. Os erros públicos não mudam.

## Interfaces internas

    // pipewire_decode.go
    func decodeBatch(data []byte) ([]pwObject, error)          // ErrInvalidResponse unless a JSON array
    func decodeObjects(objects []pwObject) ([]endpoint, error) // the rules of decodeDump

    // pipewire_state.go
    type objectState map[int]pwObject
    func (s objectState) apply(objects []pwObject) (changed bool)
    func (s objectState) endpoints() ([]endpoint, error)

    // pipewire.go
    func streamPipeWire(ctx context.Context, batches chan<- []byte) error
    func streamCommand(ctx context.Context, batches chan<- []byte, name string, args ...string) error

    // watch.go
    type streamFunc func(ctx context.Context, batches chan<- []byte) error
    func watch(ctx context.Context, lang language.Tag, stream streamFunc) <-chan Update

    // internal/tui
    func (l list) updated(devices []audio.Device) list
    type updateMsg audio.Update // replaces devicesMsg
    func New(updates <-chan audio.Update) tea.Model

    // cmd/knob/main.go
    type watchFunc func(context.Context) <-chan audio.Update
    func run(stderr io.Writer, watch watchFunc, opts ...tea.ProgramOption) int

`streamCommand` só retorna depois que o processo termina e sempre devolve um erro: um fluxo que acaba é uma falha, mesmo com código 0. `decodeDump` passa a ser uma função auxiliar dos testes, que une `decodeBatch` e `decodeObjects`, para manter os cenários atuais.

## Decisões

- **Estado:** guarda só `Node`, `Device` e `Metadata`. Qualquer outro tipo, ou `info` nulo, remove o `id` do mapa, o que também resolve números reutilizados. `apply` devolve `false` quando nada guardado mudou, como nos avisos de outros programas.
- **Metadata:** cada entrada do lote substitui a mesma `key` guardada, e as outras chaves permanecem. Uma entrada com `value` nulo ou ausente remove a chave (a captura não mostrou esse caso; a regra é preventiva). Nós e dispositivos são trocados inteiros.
- **Ordem de interpretação:** os objetos são lidos por `id` crescente, para que o resultado não dependa da ordem do mapa.

| Tempo | Valor | Regra |
| --- | --- | --- |
| Agrupamento | 100 ms | Conta da primeira mudança e não é renovado, para que uma sequência contínua também apareça |
| Estado inválido | 1 s | Um estado que não pode ser interpretado espera a próxima mudança. Se durar mais que isso, é falha |
| Primeira lista | 4 s | Com até 1 s para encerrar o processo, respeita os 5 s do RF-012 |
| Nova tentativa | 2 s | Conta do fim da anterior |

- **JSON inválido:** é falha imediata, sem a espera de 1 s, porque os lotes seguintes não seriam confiáveis.
- **Entrega:** a lista ainda não lida pela interface é trocada pela mais nova. Uma lista igual à última entregue não é enviada. Depois de uma falha, a primeira lista é sempre enviada.
- **Processo:** `exec.CommandContext` com `WaitDelay` de 1 s, como hoje. A saída passa por um `io.Pipe`, lido por um `json.Decoder`, para que `WaitDelay` continue valendo com um filho que segure o pipe.
- **Seleção:** `updated` procura o ID selecionado. Se ele sumiu, usa a mesma posição, limitada ao último. Se a lista estava vazia, equivale a `newList`.
- **Interrupção:** uma falha com lista na tela liga `paused` e mantém o estado `ready`. Sem lista, vale `failed`. Uma aba vazia também conta como lista.
- **Encerramento:** ao sair, `run` cancela o contexto e lê o canal até ele fechar. Isso garante o RF-014 e leva no máximo 1 s.

## Restrições

- Nenhuma dependência nova.
- Nada exportado cita PipeWire, `pw-dump` ou JSON.
- Funções com até 60 linhas e complexidade cognitiva até 15. O laço de `watch` precisa ser dividido.
- Testes de tempo usam `testing/synctest`. Nenhum teste executa o `pw-dump` real.

## Pontos de atenção

- **Lote cortado pelo encerramento:** cancelar no meio de um JSON não vira resposta inválida (task 2).
- **Interface parada:** com o canal sem leitura, o processo continua sendo lido e não trava (task 3).
- **Cancelamento durante a espera de 2 s:** o canal fecha na hora (task 3).
- **Interface que falha ao abrir:** `run` termina com código 1, sem travar à espera do canal (task 4).
- **Todos os dispositivos removidos:** é uma lista vazia, não uma falha (tasks 1 e 4).

## Riscos

- A captura mostrou metadata parcial. A regra de `apply` foi atualizada acima, e a task 1 ganhou um teste de regressão com o lote real.
- Não foi verificado como o `pw-dump` se comporta quando o serviço reinicia. Se ele não encerrar, a queda não será percebida. A task 5 testa isso, com autorização.
- Se o Knob for morto com `SIGKILL`, o processo pode sobrar até a próxima mudança do sistema. O RF-014 não cobre esse caso.

## Validação

`make check` e as conferências manuais dos CA-006 a CA-009. As que alteram o áudio são feitas pelo usuário ou com autorização prévia, e o estado inicial é restaurado.
