# Spec: mudo

## Contexto

A tela já mostra quais dispositivos estão mudos, e a [01-volume](../01-volume/spec.md) cria as alterações no áudio, com falhas, encerramento e linha de ações. Falta silenciar e reativar um dispositivo.

Esta spec foi escrita antes da conclusão da 01, a pedido do usuário. Ela deve ser conferida contra o resultado da 01 antes do `plan.md`.

## Objetivo

Silenciar e reativar, com uma tecla, a saída ou a entrada selecionada.

## Mudo

- **RF-001:** `m` silencia o dispositivo selecionado, ou o reativa se estiver mudo. Vale nas duas abas.
- **RF-002:** `m` pede o estado oposto ao que está na tela. Se outro programa já tiver feito a mesma mudança, o resultado continua sendo o pedido.
- **RF-003:** em toques seguidos, cada um inverte o pedido anterior, e o último vale. Dois toques rápidos terminam no estado inicial.
- **RF-004:** a tela mostra somente o estado confirmado pelo sistema, em até 1 segundo depois da alteração.
- **RF-005:** a alteração vale para o dispositivo selecionado no momento do toque, mesmo que a seleção ou a aba mude em seguida. Se ele for removido, um pedido ainda não aplicado é descartado.
- **RF-006:** silenciar e reativar não alteram o volume, o balanço nem o dispositivo padrão. Mudo e volume do mesmo dispositivo podem mudar juntos, sem que um atrase ou desfaça o outro.
- **RF-007:** `m` não faz nada durante o carregamento, na tela de falha, com `Updates paused`, em uma aba vazia, com o aviso de tamanho ou quando o mudo é desconhecido.

## Rodapé

- **RF-008:** a linha de ações mostra `m mute` depois de `h/l volume` ou `h/l gain`, somente quando a tecla funciona. O texto é o mesmo para silenciar e reativar.
- **RF-009:** cada ação aparece de forma independente. Com volume desconhecido e mudo conhecido, a linha mostra só `m mute`.

```text
 h/l volume · m mute
 j/k move · tab switch · t theme · q quit
```

## Falhas e encerramento

- **RF-010:** uma falha mostra `Could not mute` ou `Could not unmute`, conforme o pedido, e a causa. Prazo, prioridade, sumiço do aviso, ferramenta ausente e encerramento seguem a 01 (RF-013 a RF-018).

```text
 Knob  Could not mute: audio tool not found: pactl
```

## Decisões

- **Pedir o estado final**, em vez de pedir ao sistema que alterne: se outro programa mudar o mudo no mesmo instante, o Knob não o desfaz por engano. Em troca, `m` depende de um mudo conhecido.
- **Texto fixo `m mute`**, em vez de alternar com `m unmute`: o rodapé não muda a cada toque, e o estado já aparece ao lado do nome.

## Fora de escopo

- Definir o dispositivo padrão.
- Silenciar todos os dispositivos ou um programa específico.
- Reativar automaticamente ao aumentar o volume.

## Critérios de aceite

- **CA-001:** testes confirmam silenciar e reativar nas duas abas, e que o pedido leva o estado final. (RF-001 e RF-002)
- **CA-002:** testes confirmam dois e três toques seguidos, antes e depois da confirmação do sistema. (RF-003 e RF-004)
- **CA-003:** testes confirmam a troca de seleção, a troca de aba e a remoção do dispositivo durante a alteração. (RF-005)
- **CA-004:** testes confirmam mudo e volume alterados juntos no mesmo dispositivo. (RF-006)
- **CA-005:** testes confirmam cada situação em que `m` não faz nada e a linha de ações, inclusive com só um dos valores desconhecido. (RF-007 a RF-009)
- **CA-006:** testes confirmam os dois textos de falha com ferramenta ausente, dispositivo removido e tempo esgotado. (RF-010)
- **CA-007:** em um terminal real, com autorização prévia do usuário, uma saída e uma entrada são silenciadas e reativadas. Volume, balanço e padrão são mantidos, e o estado inicial é restaurado. (RF-001, RF-004 e RF-006)
- **CA-008:** `make check` passa sem acessar o áudio da máquina, e nada exportado por `internal/audio` cita o backend. (RF-010)
