# Visão geral da arquitetura

O Knob é um único executável com três partes: inicialização, interface e áudio.

## Pacotes

```text
cmd/knob/         inicialização: argumentos, montagem das dependências e código de saída
internal/tui/     interface: estado, interação e renderização
internal/audio/   áudio: tipos do domínio e comunicação com o sistema
```

## Dependências

```text
cmd/knob ──> internal/tui ──> internal/audio ──> sistema de áudio
    └───────────────────────────────^
```

- `internal/audio` não importa `internal/tui` nem Bubble Tea.
- `internal/tui` usa os tipos do domínio de `internal/audio`, mas não conhece comandos, protocolos ou formatos do sistema.
- `cmd/knob` apenas conecta as partes e não contém regras de negócio.

## Fluxo

1. O usuário pressiona uma tecla e a TUI a traduz em uma intenção.
2. A TUI pede a operação à camada de áudio, fora do loop de interface.
3. A camada de áudio fala com o sistema e devolve dados do domínio ou um erro.
4. A TUI atualiza seu estado e renderiza a tela.

Mudanças que chegam do sistema, feitas pelo usuário em outro programa ou pelo próprio Knob, seguem outro caminho: a camada de áudio mantém um acompanhamento aberto com o sistema e envia uma nova lista ou uma falha. A TUI lê cada atualização em um comando, pede a próxima e redesenha a tela.

## Princípios

- **O sistema é a fonte da verdade.** O Knob mostra o estado confirmado pelo sistema, não o que supõe ter aplicado.
- **Desconhecido não é zero.** Um valor que não pôde ser lido é representado e exibido como desconhecido.
- **Falhas são parte da interface.** Um erro de áudio é mostrado ao usuário e não encerra a aplicação sem explicação.

## Decisões

- **Sistema de áudio:** a camada de áudio acompanha o PipeWire pelo `pw-dump --monitor`, que só lê. Usar o aviso só para refazer a consulta não bastaria, porque cada consulta gera novos avisos. Por isso o estado é mantido no Knob. O motivo está no [plano da entrega 002](../issues/002-device-discovery/plan.md). As alterações usam o `pactl`, que preserva o balanço entre canais e informa a falha pelo código de saída. O motivo está na [spec da entrega 005](../issues/005-device-actions/01-volume/spec.md). Outros backends entram dentro de `internal/audio`, sem mudar a interface pública.

## Detalhes por camada

- [Camada de áudio](audio.md)
- [Camada de interface](tui.md)
