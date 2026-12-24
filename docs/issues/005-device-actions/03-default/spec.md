# Spec: dispositivo padrão

## Contexto

A tela já mostra o dispositivo padrão de cada aba, e as subentregas [01-volume](../01-volume/spec.md) e [02-mute](../02-mute/spec.md) cobrem volume e mudo. Falta trocar o padrão, por exemplo do alto-falante para o fone.

Esta spec foi escrita antes da conclusão da 01 e da 02, a pedido do usuário. Ela deve ser conferida contra o resultado das duas antes do `plan.md`.

## Objetivo

Tornar padrão, com uma tecla, a saída ou a entrada selecionada.

## Padrão

- **RF-001:** `d` torna o dispositivo selecionado o padrão da sua aba. A saída e a entrada padrão são independentes.
- **RF-002:** a escolha é a preferência do sistema, e não só do Knob. Ela continua valendo depois que o Knob fecha.
- **RF-003:** a tela marca como `default` somente o dispositivo confirmado pelo sistema, em até 1 segundo depois da alteração. Se o sistema mantiver outro padrão, a tela mostra esse outro.
- **RF-004:** a seleção e a ordem da lista não mudam com a troca.
- **RF-005:** em trocas seguidas na mesma aba, vale a última.
- **RF-006:** a alteração vale para o dispositivo selecionado no momento do toque, mesmo que a seleção ou a aba mude em seguida. Se ele for removido, um pedido ainda não aplicado é descartado.
- **RF-007:** trocar o padrão não altera volume nem mudo de nenhum dispositivo.
- **RF-008:** `d` não faz nada se o selecionado já é o padrão, durante o carregamento, na tela de falha, com `Updates paused`, em uma aba vazia ou com o aviso de tamanho. Com padrão desconhecido, a tecla funciona.

## Rodapé

- **RF-009:** a linha de ações mostra `d default` por último, somente quando a tecla funciona. Assim ela some no dispositivo que já é o padrão, sem mover as outras.

```text
 h/l volume · m mute · d default
 j/k move · tab switch · t theme · q quit
```

## Falhas e encerramento

- **RF-010:** uma falha mostra `Could not set default` e a causa. Prazo, prioridade, sumiço do aviso, ferramenta ausente e encerramento seguem a 01 (RF-013 a RF-018).

```text
 Knob  Could not set default: audio tool not found: pactl
```

## Decisões

- **Sem confirmação**, em vez de perguntar antes: a troca é fácil de desfazer. Em troca, um toque acidental muda por onde o som sai.
- **O sistema decide o que acontece com os programas abertos**, em vez de o Knob movê-los: em geral, os que seguem o padrão mudam, e os presos a um dispositivo ficam onde estão.

## Fora de escopo

- Mover um programa específico para outro dispositivo.
- Limpar a preferência e voltar à escolha automática.
- Trocar a saída e a entrada do mesmo aparelho de uma vez.
- Trocar porta ou perfil do dispositivo.

## Critérios de aceite

- **CA-001:** testes confirmam a troca em cada aba, sem mudar o padrão da outra. (RF-001)
- **CA-002:** testes confirmam que a marca só muda com a lista vinda do sistema, que um padrão diferente do pedido aparece como está, e que seleção e ordem são mantidas. (RF-003 e RF-004)
- **CA-003:** testes confirmam trocas seguidas, troca de seleção, troca de aba e remoção do dispositivo durante a alteração. (RF-005 e RF-006)
- **CA-004:** testes confirmam cada situação em que `d` não faz nada, o caso de padrão desconhecido e a linha de ações, que cabe em 60 colunas. (RF-008 e RF-009)
- **CA-005:** testes confirmam a falha com ferramenta ausente, dispositivo removido e tempo esgotado. (RF-010)
- **CA-006:** em um terminal real, com autorização prévia do usuário, a saída e a entrada padrão são trocadas, e a escolha continua depois de fechar o Knob. Volume e mudo são mantidos, e o estado inicial é restaurado. (RF-001 a RF-003 e RF-007)
- **CA-007:** `make check` passa sem acessar o áudio da máquina, e nada exportado por `internal/audio` cita o backend. (RF-010)
