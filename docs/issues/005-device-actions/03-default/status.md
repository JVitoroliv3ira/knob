# Status: dispositivo padrão

**Resultado:** `d` torna o dispositivo selecionado o padrão da sua aba, na saída ou na entrada. A escolha é gravada no sistema com `set-default-sink` ou `set-default-source`, e continua depois que o Knob fecha. A marca `default` só muda com a lista confirmada, e a linha de ações mostra `d default` por último.

**Critérios:** CA-001 a CA-005 atendidos por testes, incluindo a falha por ferramenta ausente. CA-007 atendido: `make check` passa e `go doc` não cita o backend. CA-006 não verificado.

**Verificação manual sem alterar o áudio:** nesta máquina, a saída e a entrada selecionadas já são o padrão. Por isso, `d` não faz nada, e não há falha para mostrar sem trocar o padrão. A falha de `d` fica coberta pelos testes. O mesmo aviso foi conferido em pseudo-terminal para `l` e `m`.

**Desvios e ajustes:**
- A linha de ações passa a mostrar `d default` quando a tecla funciona. Por isso, os valores esperados de `TestActionsLine` (02) e `TestVolumeUnavailable` (01) ganharam `d default`.
- `request[T]` ganhou `changed` e `confirmed`, para que o mudo e o padrão usem as mesmas regras.

**Pendências:**
- CA-006: trocar o padrão no áudio real e restaurar a preferência anotada, com `pw-metadata`. Depende de autorização do usuário, porque o som dos programas abertos pode mudar de aparelho.
- A falha de `d` com o `pactl` ausente não foi vista no terminal real, pelo motivo acima.
