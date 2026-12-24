# Status: listagem de dispositivos

**Resultado:** a tela lista os dispositivos de cada aba, com seleção por `j`/`k`, rolagem, aba vazia, carregamento e falha. `make check` passa com código 0.

## Critérios

- CA-001 a CA-007: atendidos pelos testes de `internal/tui` e `cmd/knob`, com fakes; sem acesso ao áudio.
- CA-008: saídas e entradas batem com `wpctl status` (nomes, volumes, padrão), em tmux isolado e somente leitura. `NO_COLOR=1`, `pw-dump` fora do `PATH` e troca de tema conferidos. A aparência visual fica para o usuário confirmar.
- CA-009: `make check` com código 0.

## Desvios

- Ordem TDD da Task 3: o código de `model.go`, `view.go` e `main.go` foi escrito antes dos testes novos. O checkbox "ver os cenários falharem" ficou desmarcado. Compensação: uma mutação (sem `j`) derrubou 8 testes, e sete mutações apontadas pela revisão agora são pegas pelos testes.
- `styles.gradient` devolve `[]lipgloss.Style`, não `[]color.Color`, para manter os estilos no `styles.go`.
- RF-014: a causa ocupa até 3 linhas, e título e orientação ficam acima, num total de até 6. Aprovado pelo usuário.
- Fora do plano, por decisão do usuário: o microfone do fone Bluetooth fica de fora da lista. A revisão mostrou que esse nó é a única entrada pública do fone, e não uma cópia; o usuário manteve a exclusão mesmo assim. A regra está em `docs/architecture/audio.md`, e a RF-001 da 002 registra a exceção.
- Revisão com subagente (Opus, contexto novo): sem achados críticos. Os importantes de testes foram cobertos com 7 testes, que pegam cada mutação listada. Ficou pendente, como menor: um `bluez5.loopback` que não seja booleano derruba a lista inteira. Só importa se o WirePlumber mudar o tipo do campo.

## Pendências

- Atualização ao vivo, falhas recuperáveis e encerramento garantido da consulta: subentrega 03.
