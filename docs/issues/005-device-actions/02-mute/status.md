# Status: mudo

**Resultado:** `m` silencia o dispositivo selecionado, ou o reativa, nas duas abas. O pedido leva o estado final, `1` ou `0`, e não uma inversão. Toques seguidos terminam no último estado pedido, e volume e mudo do mesmo dispositivo não esperam um pelo outro. A linha de ações mostra `m mute` de forma independente de `h/l`.

**Critérios:** CA-001 a CA-006 atendidos por testes. CA-008 atendido: `make check` passa e `go doc` não cita o backend. CA-007 não verificado.

**Verificação manual sem alterar o áudio:** com um `PATH` que só tem `pw-dump`, `m` mostra `Could not mute: audio tool not found: pactl`, a lista continua e o programa sai com código 0 sem processos restantes.

**Desvios e ajustes:**
- Pela RF-009 desta subentrega, a linha de ações passa a mostrar `m mute` mesmo com volume desconhecido. Por isso, os cenários de `TestVolumeUnavailable` da 01 mudaram: `h/l volume · m mute`, `h/l gain · m mute` e `m mute`. Não foi uma mudança de comportamento do volume.
- A conferência da spec e do plano contra a 01 não achou divergências.

**Pendências:**
- CA-007: silenciar e reativar uma saída e uma entrada no áudio real. Depende de autorização do usuário, porque altera o áudio da máquina.
- Subentrega 03-default ainda não começou.
