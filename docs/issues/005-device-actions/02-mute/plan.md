# Plano: mudo

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** silenciar e reativar com `m` a saída ou a entrada selecionada.

**Pré-requisito:** a [subentrega 01](../01-volume/plan.md) concluída. Este plano foi escrito antes do código dela e usa as interfaces lá definidas. Se a implementação divergir, atualize este plano antes da task 1.

## Abordagem

`audio.SetMuted` pede ao `pactl` o estado final, `1` ou `0`. A interface guarda, por dispositivo, o último estado enviado e o último desejado. Cada `m` inverte o desejado.

    sem alteração --m--> enviado --comando terminou--> esperando confirmação --> fim
                           |                              |
                           | m inverte o desejado         | m inverte e envia na hora
                           v                              v
                  no fim do comando, envia         novo comando
                  o desejado se for diferente

Diferente do volume, o próximo comando não espera a confirmação do sistema: o pedido é absoluto e não depende do valor na tela. A alteração continua guardada até a confirmação só para que um `m` nesse intervalo inverta o último pedido, e não o estado velho da tela.

Alternativas descartadas:

- **`toggle` do `pactl`:** se outro programa mudar o mudo no mesmo instante, o resultado seria o contrário do que o usuário pediu.
- **Ignorar `m` durante uma alteração:** dois toques rápidos terminariam no estado errado, contra o RF-003.
- **Um só estado para volume e mudo:** um atrasaria o outro, contra o RF-006.

## Arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `internal/audio/control.go`, `pactl.go` | `SetMuted` e seus argumentos |
| `internal/tui/mute.go` | Novo. Alteração de mudo em andamento |
| `internal/tui/model.go`, `view.go` | Tecla `m`, linha de ações e falha com o nome da ação |
| `cmd/knob/main.go` | Ligação de `SetMuted` |
| `README.md`, `docs/architecture/audio.md`, `tui.md` | Tecla e controle |

## Interface pública de `internal/audio`

    // SetMuted mutes or unmutes a device. It leaves the volume as it is.
    func SetMuted(ctx context.Context, id string, muted bool) error

## Interfaces internas

    // internal/audio/pactl.go
    func muteArgs(direction Direction, name string, muted bool) []string

    // internal/tui/mute.go
    type muteChange struct {
        seq      int  // tells this command from an older one
        sent     bool // state asked by the last command
        wanted   bool // state after every key press
        returned bool // the command ended and its confirmation is missing
    }
    type muteDoneMsg struct { id string; seq int; err error }
    type muteExpiredMsg struct { id string; seq int }

    // internal/tui/model.go
    type Actions struct {
        ChangeVolume func(id string, delta int) error
        SetMuted     func(id string, muted bool) error
    }
    type action int // actionVolume, actionMute and actionUnmute
    type actionFailure struct { action action; err error } // replaces actionErr

    // cmd/knob/main.go: audioSystem gains
    setMuted func(ctx context.Context, id string, muted bool) error

## Decisões

- **Confirmação:** a alteração termina quando o comando acabou e a lista mostra o mudo igual a `sent`, ou 1 segundo depois do fim do comando (`confirmWait`). Se a lista chegar antes do fim do comando, a alteração termina junto com ele.
- **Fim do comando com `wanted` diferente de `sent`:** envia `wanted` na hora, com um novo `seq`. Só o último desejado é enviado: três toques rápidos geram no máximo dois comandos.
- **Falha:** o título vem de `sent`, `Could not mute` ou `Could not unmute`. O desejado ainda não enviado é descartado.
- **Título da falha:** a View escolhe o texto a partir de `action`. O Model não guarda texto pronto.
- **Descarte:** igual ao do volume. A alteração some se o dispositivo sair da lista ou ficar com mudo desconhecido, e todas somem com `Updates paused`.
- **Contador de `seq`:** o mesmo do volume. Os dois tipos de mensagem são diferentes, então não se confundem.
- **Linha de ações:** cada ação decide se aparece. As visíveis são unidas com ` · `, na ordem volume e mudo.

## Restrições

As mesmas da [01](../01-volume/plan.md#restrições).

## Pontos de atenção

- **Segundo `m` antes de o primeiro comando terminar** e **depois dele, com a tela ainda velha:** os dois terminam no estado inicial (task 2).
- **Volume e mudo do mesmo dispositivo ao mesmo tempo:** nenhum espera o outro, e a lista que confirma um não encerra o outro por engano (task 2).
- **Outro programa muda o mudo durante a alteração:** depois do prazo, `m` volta a partir do estado da tela (task 2).
- **Falha de `m` depois de uma falha de volume:** aparece só a mais nova (task 2).

## Riscos

- Com `m` segurado, o dispositivo alterna várias vezes, e o estado final depende do momento em que a tecla é solta. É o que o RF-003 pede. Se incomodar no uso, pode ser revisto na spec.

## Validação

`make check` e a conferência manual do CA-007, só com autorização do usuário e com o estado inicial restaurado.
