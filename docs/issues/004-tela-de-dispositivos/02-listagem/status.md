# Status: listagem de dispositivos

**Resultado:** a tela lista os dispositivos de cada aba, com seleção por `j`/`k`, rolagem, aba vazia, carregamento e falha. `make check` passa com código 0.

## Critérios

- CA-001 a CA-007: atendidos pelos testes de `internal/tui` e `cmd/knob`, com fakes; sem acesso ao áudio.
- CA-008 (parcial, em tmux isolado, somente leitura): saídas batem com `wpctl status` (nomes, volumes, padrão); `NO_COLOR=1`, `pw-dump` fora do `PATH` e troca de tema conferidos. A aparência visual fica para você confirmar.
- CA-009: `make check` com código 0.

## Desvios

- Ordem TDD da Task 3: o código de `model.go`, `view.go` e `main.go` foi escrito antes dos testes novos. O checkbox "ver os cenários falharem" ficou desmarcado. Para compensar, uma mutação (sem `j`) derrubou 8 testes.
- `styles.gradient` devolve `[]lipgloss.Style`, não `[]color.Color`, para manter os estilos no `styles.go`.

## Pendências

- Entradas: o app lista `soundcore Space Q45` (nó `bluez_input`, `Audio/Source`) com 100%. O `wpctl status` não a mostra em Sources. A camada de áudio não mudou nesta subentrega; decidir se esse nó deve aparecer fica para a camada de áudio.
- Atualização ao vivo, falhas recuperáveis e encerramento garantido da consulta: subentrega 03.
