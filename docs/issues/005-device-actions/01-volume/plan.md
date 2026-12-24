# Plano: volume e ganho

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** mudar com `h`/`l` o volume da saída ou o ganho da entrada selecionada.

## Abordagem

`audio.ChangeVolume` executa um `pactl` por alteração. A interface traduz a tecla em pontos, chama essa função em um `tea.Cmd` e guarda, por dispositivo, a alteração em andamento. O valor na tela só muda quando chega uma lista do `Watch`, como hoje.

    h/l -> volumeChange -> tea.Cmd -> audio.ChangeVolume -> pactl
                                                             |
    tela <- updateMsg <- audio.Watch <- pw-dump --monitor <--+

Cada dispositivo tem no máximo um comando de volume por vez. Os toques seguintes acumulam pontos, enviados juntos quando o anterior estiver confirmado:

    sem alteração --tecla--> enviado --comando terminou--> esperando confirmação
                                                             |
      volume diferente do inicial na lista, ou 1 s sem mudança
                                                             |
          pending = 0: fim   <---------------------------->   pending ≠ 0: envia o resto

Alternativas descartadas:

- **Um `pactl` por toque, sem esperar:** a tecla segurada abriria dezenas de processos. O limite seria calculado sobre um volume velho e poderia ser ultrapassado, porque o `pactl` não tem limite próprio.
- **Enviar o volume final, em vez da diferença:** resolveria o limite, mas o `pactl` igualaria os canais, contra o RF-007.
- **Mostrar o valor esperado antes da confirmação:** contraria o princípio de que o sistema é a fonte da verdade.
- **Fila na camada de áudio:** ela não conhece o volume mostrado nem a seleção, e precisaria de outro canal para informar falhas.

## Fatos verificados

Com `pactl` 17.0 e PipeWire 1.6.9, sem alterar o áudio:

| Fato | Fonte |
| --- | --- |
| `pactl -- <comando> <nome>` funciona, e o `--` impede que `-5%` seja lido como opção | Consulta com `get-sink-volume` |
| Dispositivo inexistente e servidor ausente saem com código 1 e a causa em stderr | Consulta |
| `+5%` soma o valor a cada canal, na mesma escala da tela | Código do `pactl` |
| O Bubble Tea não espera os comandos em andamento ao sair | Código da versão 2.4.1 |

## Arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `internal/audio/control.go` | Novo. `ChangeVolume` e o prazo |
| `internal/audio/pactl.go` | Novo. Argumentos e execução do `pactl` |
| `internal/audio/device.go` | `ErrRefused`, montagem e leitura do ID |
| `internal/audio/pipewire.go` | `commandError` recebe o erro que classifica a falha |
| `internal/tui/volume.go` | Novo. Cálculo dos pontos e alteração em andamento |
| `internal/tui/model.go`, `view.go` | Teclas, mensagens, aviso de falha e linha de ações |
| `internal/tui/layout.go` | Rodapé de duas linhas |
| `cmd/knob/changes.go` | Novo. Espera das alterações em andamento ao sair |
| `cmd/knob/main.go` | Ligação de `ChangeVolume` |
| `README.md`, `docs/architecture/*.md` | Teclas, requisito e controle |

## Interface pública de `internal/audio`

    // ErrRefused means the audio service did not accept a change.
    var ErrRefused = errors.New("audio service refused")

    // ChangeVolume adds delta percentage points to the volume of a device. It
    // keeps the balance between channels and does not limit the result.
    func ChangeVolume(ctx context.Context, id string, delta int) error

O texto de `ErrTimeout` passa de `audio query timed out` para `audio request timed out`, porque agora vale também para alterações.

## Interfaces internas

    // internal/audio/device.go
    func deviceID(direction Direction, name string) string
    func parseDeviceID(id string) (Direction, string, error)

    // internal/audio/pipewire.go
    func commandError(kind error, name string, err error, stderr string) error

    // internal/audio/control.go
    const controlTimeout = 2 * time.Second

    // internal/audio/pactl.go
    func volumeArgs(direction Direction, name string, delta int) []string
    func runControl(ctx context.Context, timeout time.Duration, name string, args ...string) error

    // internal/tui/volume.go
    const (
        volumeStep  = 5
        maxVolume   = 150
        confirmWait = time.Second
    )
    func fitDelta(volume, delta int) int
    type volumeChange struct {
        seq      int  // tells this command from an older one
        from     int  // confirmed volume when the command was sent
        target   int  // volume expected once every key press is applied
        pending  int  // points asked for but not sent yet
        returned bool // the command ended and its confirmation is missing
    }
    func (c volumeChange) pressed(step int) volumeChange
    type volumeDoneMsg struct { id string; seq int; err error }
    type volumeExpiredMsg struct { id string; seq int }

    // internal/tui/model.go
    // Actions are the changes the interface can ask the audio layer for.
    type Actions struct {
        ChangeVolume func(id string, delta int) error
    }
    func New(updates <-chan audio.Update, actions Actions) tea.Model

    // cmd/knob/changes.go
    type changes struct { /* mutex, closed flag and WaitGroup */ }
    func (c *changes) do(change func() error) error
    func (c *changes) close()

    // cmd/knob/main.go
    type audioSystem struct {
        watch        watchFunc
        changeVolume func(ctx context.Context, id string, delta int) error
    }
    func run(stderr io.Writer, system audioSystem, opts ...tea.ProgramOption) int

`Actions` e `audioSystem` são structs, e não parâmetros soltos, porque a 02 e a 03 acrescentam uma função a cada um sem mudar as chamadas existentes.

## Decisões

- **Pontos:** `fitDelta` devolve a parte de `delta` que respeita os limites. Para cima, o teto é o maior entre o volume atual e 150, o que atende ao RF-003. `pressed` aplica `fitDelta` sobre `target`, para que a ordem dos toques conte: no teto, `l` não acumula, e o `h` seguinte já diminui.
- **Resto:** ao enviar `pending`, `fitDelta` é aplicado de novo sobre o volume confirmado. Se o resultado for 0, a alteração termina.
- **Confirmação:** vale a primeira lista em que o volume do dispositivo difere de `from`, e não a igualdade com `target`, porque alguns aparelhos arredondam. Se a lista chegar antes do fim do comando, a confirmação acontece no fim dele. O prazo de 1 segundo conta do fim do comando e usa `tea.Tick`.
- **Mensagens antigas:** `volumeDoneMsg` e `volumeExpiredMsg` cujo `seq` não é o da alteração atual são ignoradas. O contador de `seq` fica no Model e só cresce.
- **Descarte:** a alteração some quando o dispositivo sai da lista ou fica com volume desconhecido. Com `Updates paused`, todas somem, porque o volume deixa de ser confiável. O comando já enviado termina sozinho.
- **Estado por dispositivo:** um `map[string]volumeChange` no Model, copiado com `maps.Clone` antes de cada mudança, para que um Model antigo não seja alterado.
- **Falha:** o Model guarda o erro em `actionErr`, e a View monta `Could not change volume: <causa>`. A causa passa por `cleanText`, e a linha é cortada com `…`. Qualquer tecla limpa `actionErr` antes de ser tratada.
- **Causa em inglês:** `runControl` acrescenta `LC_ALL=C` ao ambiente, porque o `pactl` traduz as mensagens.
- **Falha do comando:** o `pactl` que sai com erro vira `ErrRefused`. `ErrServiceUnavailable` seria enganoso para um dispositivo removido.
- **Encerramento:** `changes.do` recusa alterações novas depois de `close`, e `close` espera as que começaram. O contexto delas não é cancelado ao sair: elas terminam, ou expiram em 2 segundos.
- **Rodapé:** `regions` ganha `actions`, desenhada na penúltima linha. `contentSpare` vai de 2 para 3, e `contentRows` em 60×15, de 9 para 8.

## Restrições

- Nenhuma dependência nova.
- Nada exportado cita PipeWire, `pactl` ou JSON.
- Nenhum teste executa o `pactl` real: os testes de `ChangeVolume` trocam o `PATH` por um diretório com um `pactl` falso.
- Testes de tempo usam `testing/synctest`. Processos falsos são encerrados por cancelamento, não por espera.
- Funções com até 60 linhas e complexidade cognitiva até 15.

## Pontos de atenção

- **ID com dois-pontos no nome**, como `input:bluez_input.F4:9D`: só o primeiro separa a direção (task 1).
- **`l` no teto seguido de `h`**, com a tecla ainda sendo processada: o `h` diminui na hora (task 2).
- **Aparelho que ignora a alteração:** o prazo libera a próxima, sem travar as teclas (task 4).
- **Causa com quebra de linha ou sequência de controle:** não quebra a primeira linha (task 4).
- **`l` seguido imediatamente de `q`:** o Knob sai com código 0, sem deixar processo (task 5).

## Riscos

- Se outro programa mudar o volume no mesmo instante, a soma pode passar de 150%. A spec deixa esse caso fora de escopo.
- Um aparelho que arredonda pode ficar 1 ponto fora do esperado. O erro não se acumula, porque cada envio parte do volume confirmado.

## Validação

`make check` e a conferência manual do CA-008, só com autorização do usuário e com o estado inicial restaurado.
