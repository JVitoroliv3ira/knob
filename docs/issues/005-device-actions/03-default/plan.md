# Plano: dispositivo padrão

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** tornar padrão com `d` a saída ou a entrada selecionada.

**Pré-requisito:** as subentregas [01](../01-volume/plan.md) e [02](../02-mute/plan.md) concluídas. Este plano foi escrito antes do código delas e usa as interfaces lá definidas. Se a implementação divergir, atualize este plano antes da task 1.

## Abordagem

`audio.SetDefault` pede ao `pactl` o novo padrão da direção do dispositivo. O fluxo na interface é o mesmo do mudo: um pedido absoluto, com o último enviado e o último desejado. Mudam só a chave, que é a direção, e o valor, que é o ID do dispositivo.

Com dois usos iguais, `muteChange` vira um tipo genérico, `request[T]`, usado pelo mudo com `bool` e pelo padrão com `string`.

Alternativas descartadas:

- **Copiar a lógica do mudo:** as mesmas regras de ordem, prazo e descarte ficariam em dois lugares.
- **Extrair o tipo genérico já na 02:** seria uma abstração sem segundo uso.
- **`pw-metadata`:** muda a preferência sem requisito novo, mas grava qualquer nome, mesmo de um dispositivo que não existe, e o Knob não perceberia a falha.

## Fatos verificados

No código do `pipewire-pulse` 1.6.9 e em consultas somente de leitura:

| Fato | Consequência |
| --- | --- |
| `set-default-sink` grava `default.configured.audio.sink`, a preferência do sistema | Atende ao RF-002 sem trabalho extra |
| Um nome inexistente é recusado | Aparece como falha |
| O sistema escolhe o padrão efetivo a partir da preferência, e a tela lê o efetivo | Os dois podem diferir, como o RF-003 prevê |
| O nome `@NONE@` limpa a preferência | Permite restaurar uma direção que não tinha preferência antes do teste |

## Arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `internal/audio/control.go`, `pactl.go` | `SetDefault` e seus argumentos |
| `internal/tui/request.go` | Novo. Pedido absoluto em andamento, extraído de `mute.go` |
| `internal/tui/mute.go` | Passa a usar `request[bool]` |
| `internal/tui/default.go` | Novo. Troca do padrão de uma direção |
| `internal/tui/model.go`, `view.go` | Tecla `d`, linha de ações e título da falha |
| `cmd/knob/main.go` | Ligação de `SetDefault` |
| `README.md`, `docs/architecture/audio.md`, `tui.md` | Tecla e controle |

## Interface pública de `internal/audio`

    // SetDefault makes a device the system default of its direction.
    func SetDefault(ctx context.Context, id string) error

## Interfaces internas

    // internal/audio/pactl.go
    func defaultArgs(direction Direction, name string) []string

    // internal/tui/request.go
    // request is a change to an absolute value, in progress.
    type request[T comparable] struct {
        seq      int
        sent     T    // value asked by the last command
        wanted   T    // value after every key press
        returned bool // the command ended and its confirmation is missing
    }

    // internal/tui/default.go
    type defaultDoneMsg struct { direction audio.Direction; seq int; err error }
    type defaultExpiredMsg struct { direction audio.Direction; seq int }

    // internal/tui/model.go: Actions gains
    SetDefault func(id string) error
    // and action gains actionDefault

    // cmd/knob/main.go: audioSystem gains
    setDefault func(ctx context.Context, id string) error

## Decisões

- **Quando `d` funciona:** sem alteração em andamento, `d` não faz nada se `Default` do selecionado for `true`. Com uma em andamento, vale o último desejado no lugar da tela. Assim, `d` em B e logo depois `d` em A volta para A, mesmo que a tela ainda mostre A como padrão. É a combinação do RF-005 com o RF-008. A linha de ações segue a mesma regra.
- **Confirmação:** a alteração termina quando o comando acabou e o dispositivo `sent` aparece com `Default` igual a `true`, ou 1 segundo depois do fim do comando. Um sistema que mantém outro padrão, ou um padrão desconhecido, termina pelo prazo e não é falha.
- **Dispositivo removido:** se o desejado ainda não enviado sair da lista, ele é descartado, e vale o já enviado. Se o enviado sair da lista e não houver outro desejado, a alteração some. Se houver, o outro é enviado no fim do comando.
- **Direções:** saída e entrada têm pedidos separados, que podem andar juntos.
- **Falha:** o título é `Could not set default`. O desejado ainda não enviado é descartado.
- **`Updates paused`:** descarta os pedidos em andamento, como nas anteriores.
- **Linha de ações:** `d default` é sempre a última. A linha completa tem 31 colunas e cabe em 60.

## Restrições

As mesmas da [01](../01-volume/plan.md#restrições).

## Pontos de atenção

- **`d` em B, `k` até A e `d` antes da confirmação:** o padrão final é A (task 3).
- **Fone que desconecta logo depois de `d`:** a alteração some, sem travar o próximo `d` (task 3).
- **Aparelho com saída e entrada:** `d` em `Outputs` não muda a entrada (task 3).
- **Sistema que recusa o padrão sem informar erro:** a tela mostra o padrão real, e `d` volta a funcionar depois do prazo (task 3).

## Riscos

- Trocar o padrão pode mover o som de programas abertos, inclusive durante o teste manual. O pedido de autorização precisa dizer isso.
- Nesta máquina, a entrada não tinha preferência gravada em 24/12/2026, só a escolha automática. Escolher de novo a entrada antiga não restauraria esse estado: é preciso limpar a preferência com `@NONE@`.

## Validação

`make check` e a conferência manual do CA-006, só com autorização do usuário e com o estado inicial restaurado.
