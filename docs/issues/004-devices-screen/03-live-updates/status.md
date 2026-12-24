# Status: atualização ao vivo

**Resultado:** o código das tasks 1 a 5 está pronto, e `make check` passa com código 0. Falta a captura de mudanças da task 1. CA-007 foi confirmado pelo usuário em terminal real. A subentrega não está concluída até as pendências restantes.

## Critérios

- CA-001 a CA-005: testes com fakes e tempo simulado (`synctest`), em `audio` e `tui`.
- CA-006: teste com processo falso (`TestStreamCommandStops`). No terminal, `q` e `Ctrl+C` não deixaram `pw-dump` rodando.
- CA-009: com o Knob parado por 60 s, o `pw-dump --monitor` foi o mesmo processo, e não havia outro.
- CA-010: `make check` passa, e `go doc` de `internal/audio` não cita PipeWire, `pw-dump` nem JSON.
- CA-007: o usuário testou em `./knob` e confirmou que a tela acompanha as mudanças.
- CA-008: com autorização, os serviços `pipewire`, `pipewire-pulse` e `wireplumber` foram reiniciados. O aviso apareceu em 2 s e a lista voltou em 4 s, sem ação do usuário. Padrões e volumes voltaram ao anotado, depois de restaurar o volume do fone `soundcore Space Q45` de 40% para 100%, com autorização.

## Desvios

- Task 1: a captura real (331 lotes, com volume, mudo, padrão e porta) mostrou que a metadata `default` chega só com as entradas alteradas. Trocar o objeto inteiro faria o padrão de entrada sumir ao mudar o padrão de saída. O plano foi atualizado antes do código, e `apply` mescla a metadata por chave. Testes: `TestObjectStateMetadataMerge`, `TestObjectStateMetadataRemoval` e a sequência de checkpoints. A remoção de chave (`value` nulo) é uma regra preventiva: a captura não a mostrou.
- Task 1: a conexão e a remoção de aparelho não foram capturadas, porque o usuário não conseguiu fazer esse passo. O `testdata/pw-monitor.json` tem 150 lotes da captura, reduzidos aos objetos que o Knob lê e sem MAC.
- `streamPipeWire` ficou na task 3, e não na 2: sem uso, ela reprovaria o lint no commit da 2.
- Task 4: `updated` e o aviso foram escritos antes de `TestListUpdated` e `TestInterruption`, então o checkbox de ver os cenários falharem ficou desmarcado. Compensação: mutações em `updated` (seleção por posição) e no aviso foram pegas pelos testes. A tabela ganhou duas linhas que separam seleção por ID de seleção por posição, que a tabela do plano não distinguia.
- `TestWatchEmptyListIsNotFailure` cobre o caso de `[]`, que era do `listDevices` removido.

## Pendências

- Conexão e remoção de aparelho com `pw-dump --monitor` aberto: não capturadas. A regra de remoção de nó já é coberta por testes com lotes sintéticos.
- Risco conhecido: com `SIGKILL`, o `pw-dump` pode sobrar até a próxima mudança do sistema. O RF-014 não cobre esse caso.
