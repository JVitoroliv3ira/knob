# Status: atualização ao vivo

**Resultado:** o código das tasks 1 a 5 está pronto, e `make check` passa com código 0. Falta restaurar o volume do fone no CA-008 e a captura de mudanças da task 1. CA-007 foi confirmado pelo usuário em terminal real. A subentrega não está concluída até as pendências restantes.

## Critérios

- CA-001 a CA-005: testes com fakes e tempo simulado (`synctest`), em `audio` e `tui`.
- CA-006: teste com processo falso (`TestStreamCommandStops`). No terminal, `q` e `Ctrl+C` não deixaram `pw-dump` rodando.
- CA-009: com o Knob parado por 60 s, o `pw-dump --monitor` foi o mesmo processo, e não havia outro.
- CA-010: `make check` passa, e `go doc` de `internal/audio` não cita PipeWire, `pw-dump` nem JSON.
- CA-007: o usuário testou em `./knob` e confirmou que a tela acompanha as mudanças.
- CA-008: parcial. Com autorização, os serviços `pipewire`, `pipewire-pulse` e `wireplumber` foram reiniciados. O aviso apareceu em 2 s e a lista voltou em 4 s, sem ação do usuário. Padrões e a maior parte dos volumes voltaram ao anotado. O volume do fone `soundcore Space Q45` passou de 100% para 40%, e isso espera autorização para ser restaurado.

## Desvios

- Task 1: a captura de mudanças (passos 2 e 3) não foi feita. O `testdata/pw-monitor.json` tem só a abertura, reduzida e sem o MAC do Bluetooth. `TestObjectStateSequence` cobre esse lote. A regra de que cada mudança traz o objeto inteiro ainda não foi confirmada.
- `streamPipeWire` ficou na task 3, e não na 2: sem uso, ela reprovaria o lint no commit da 2.
- Task 4: `updated` e o aviso foram escritos antes de `TestListUpdated` e `TestInterruption`, então o checkbox de ver os cenários falharem ficou desmarcado. Compensação: mutações em `updated` (seleção por posição) e no aviso foram pegas pelos testes. A tabela ganhou duas linhas que separam seleção por ID de seleção por posição, que a tabela do plano não distinguia.
- `TestWatchEmptyListIsNotFailure` cobre o caso de `[]`, que era do `listDevices` removido.

## Pendências

- Captura real (task 1, passos 2 e 3): com `pw-dump --monitor` rodando, o usuário muda volume, mudo e padrão, troca a porta e conecta e remove um aparelho. Depois disso, o `testdata` ganha os lotes reais.
- CA-008: restaurar o volume do fone para 100%, que exige autorização para alterar o áudio.
- Risco conhecido: com `SIGKILL`, o `pw-dump` pode sobrar até a próxima mudança do sistema. O RF-014 não cobre esse caso.
