# Plano: descoberta de dispositivos de áudio

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** criar `audio.ListDevices`, que devolve os dispositivos de entrada e saída com nome legível e estado atual.

## Abordagem

Uma consulta executa `pw-dump` uma vez e interpreta o JSON. Essa única resposta traz dispositivos, aparelhos, portas em uso, volume, mudo e padrão, com os acentos intactos.

O fluxo tem três etapas independentes: executar o comando, converter a resposta e aplicar as regras de nome e ordem. Só as duas primeiras conhecem o PipeWire.

Alternativas descartadas:

- **`pactl` em JSON:** troca textos com acento por `(null)`, mesmo com `LC_ALL=C.UTF-8`.
- **`pactl` ou `wpctl` em texto:** preservam os acentos, mas exigem interpretar um formato feito para leitura humana. O `pactl` ainda precisaria de várias chamadas.
- **Protocolo nativo:** evita o processo externo, mas exige uma dependência nova ou cgo, sem ganho perceptível: o `pw-dump` leva cerca de 40 ms.

## Interface pública

    type Direction string // Input, Output

    type Device struct {
        ID        string
        Name      string
        Direction Direction
        Volume    *int  // percent; nil when unknown
        Default   *bool // nil when unknown
        Muted     *bool // nil when unknown
    }

    func ListDevices(ctx context.Context) ([]Device, error)

    var ErrToolNotFound, ErrServiceUnavailable, ErrTimeout, ErrInvalidResponse error

O chamador identifica a falha com `errors.Is`. Um cancelamento devolve `context.Canceled`.

Para incluir outro backend, basta produzir a mesma lista interna de `endpoint`. A interface de backend só será criada quando o segundo existir, como pede a [camada de áudio](../../architecture/audio.md).

## Arquivos

| Arquivo em `internal/audio` | Responsabilidade |
| --- | --- |
| `device.go` | Tipos do domínio e erros |
| `discovery.go` | `ListDevices`, tempo limite, nomes repetidos e ordem |
| `pipewire_decode.go` | Converter a resposta do `pw-dump` em `endpoint` |
| `pipewire.go` | Executar o `pw-dump` e classificar falhas |
| `testdata/pw-dump.json` | Resposta real reduzida, sem endereços nem nomes pessoais |

Cada arquivo `.go`, exceto `device.go`, tem seu `_test.go`.

## Origem dos dados

| Dado | Origem no `pw-dump` |
| --- | --- |
| Dispositivo | Objeto `PipeWire:Interface:Node` com um dos `media.class` abaixo |
| ID | `<direction>:<node.name>` |
| Nome | `device.description` do aparelho indicado por `device.id`; depois `node.description`; depois `node.name` |
| Porta | `description` do `Route` do aparelho com a mesma direção e `device` igual a `card.profile.device` |
| Volume | Maior valor de `channelVolumes` em `params.Props`, como `round(cbrt(v) * 100)` |
| Mudo | `mute` em `params.Props` |
| Padrão | `default.audio.sink` e `default.audio.source` no objeto de metadados `default` |

| `media.class` | Direção |
| --- | --- |
| `Audio/Sink` | Saída |
| `Audio/Source`, `Audio/Source/Virtual` | Entrada |
| `Audio/Duplex` | Saída e entrada, como dois dispositivos |

São as classes que o `pipewire-pulse` conhece. Monitores não são objetos `Node` no PipeWire, e sim portas da saída, então não entram na lista.

## Decisões

- **ID:** o `id` numérico do PipeWire muda quando o dispositivo reconecta, por isso não é usado.
- **Volume:** o PipeWire guarda o valor em escala linear, e a raiz cúbica devolve a escala do sistema. O cálculo bateu com o `wpctl` em todos os dispositivos desta máquina, como `0.063997`, que é 40%.
- **Volume ilegível:** lista de canais ausente ou vazia e valor negativo ou não numérico resultam em desconhecido.
- **Padrão:** sem o objeto `default`, ou com valor ilegível, o padrão é desconhecido. Com o objeto presente e sem a chave, não há padrão e o valor é `false`.
- **Ordem:** comparação simples de texto, então `Áudio interno` vem depois de `HDA NVidia`. Ordenar pelas regras do idioma exigiria a dependência `golang.org/x/text`.
- **Tempo limite:** 4 segundos para o comando e 1 segundo de `WaitDelay` para encerrá-lo, somando os 5 do RF-012.

## Restrições

- Nenhuma dependência nova.
- Nada exportado cita PipeWire, `pw-dump` ou JSON.
- Funções com até 60 linhas e complexidade cognitiva até 15, como exige o lint.
- Testes não executam o `pw-dump` real nem esperam tempo real.

## Pontos de atenção

- **Objeto inesperado:** outro tipo de objeto com formato desconhecido é ignorado e não derruba a consulta (task 2).
- **Aparelho ausente:** `device.id` que aponta para um objeto inexistente usa `node.description` (task 2).
- **Entrada padrão que é um monitor:** o sistema informa o nome de uma saída, e nenhuma entrada é marcada (task 2).
- **Saída cortada:** comando com código 0 e JSON vazio ou incompleto é resposta inválida (task 2).
- **Serviço travado:** o PipeWire aceita a conexão e não responde. A consulta termina com tempo esgotado (task 3).

## Riscos

- O formato do `pw-dump` pode mudar entre versões. Foi verificado na 1.6.9, e campos opcionais ausentes viram desconhecidos.
- O `pw-dump` pode vir em um pacote separado do PipeWire. Sem ele, a falha é `ErrToolNotFound`.

## Documentação

`docs/architecture/overview.md` troca a decisão em aberto pela escolha do `pw-dump`. `docs/architecture/audio.md` registra o fluxo em três etapas. O README não muda, porque nada novo aparece para o usuário.

## Validação

`make check` e uma consulta manual somente de leitura, comparada com `wpctl status` e `pactl list` (CA-006).
