# Status: listagem de dispositivos

**Resultado:** a tela lista os dispositivos de cada aba, com seleção por `j`/`k`, rolagem, aba vazia, carregamento e falha. `make check` passa com código 0.

## Critérios

- CA-001 a CA-007: atendidos pelos testes de `internal/tui` e `cmd/knob`, com fakes; sem acesso ao áudio.
- CA-008: saídas e entradas batem com `wpctl status` (nomes, volumes, padrão), em tmux isolado e somente leitura. `NO_COLOR=1`, `pw-dump` fora do `PATH` e troca de tema conferidos. A aparência visual fica para o usuário confirmar.
- CA-009: `make check` com código 0.

## Desvios

- Ordem TDD da Task 3: o código de `model.go`, `view.go` e `main.go` foi escrito antes dos testes novos. O checkbox "ver os cenários falharem" ficou desmarcado. Uma mutação (sem `j`) derrubou 8 testes.
- `styles.gradient` devolve `[]lipgloss.Style`, não `[]color.Color`, para manter os estilos no `styles.go`.
- RF-014: a causa ocupa até 3 linhas, e título e orientação ficam acima, num total de até 6. Aprovado pelo usuário.
- Fora do plano, por decisão do usuário: o loopback do Bluetooth deixou de ser entrada. A regra está em `docs/architecture/audio.md`, e a entrega 002 foi anotada.

## Pendências

- Atualização ao vivo, falhas recuperáveis e encerramento garantido da consulta: subentrega 03.
