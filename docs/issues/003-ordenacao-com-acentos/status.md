# Status: ordenação com acentos e idioma configurável

**Resultado:** os dispositivos são ordenados pelas regras do idioma informado a `ListDevices`. Sem idioma, vale o português do Brasil. `Áudio interno` agora aparece antes de `HDA NVidia`. `make check` passa.

## Critérios

- **CA-001:** atendido. `TestFinishDevicesLanguage` ("accent does not move the base letter") e a verificação manual mostram `Áudio interno` antes de `soundcore Space Q45`.
- **CA-002:** atendido. `TestFinishDevicesLanguage` ("case does not change the position") desempata `fone` e `Fone` pelo ID.
- **CA-003:** atendido. `TestFinishDevicesLanguage` ("outputs come before inputs") e a verificação manual.
- **CA-004:** atendido. `make check` saiu com código 0, e `go mod tidy -diff` está vazio.
- **CA-005:** atendido. `TestFinishDevicesLanguage` (português, sueco e valor zero) confirma `Öl` antes de `Zeta` em português e depois em sueco.

## Desvios

- A spec previa `collate.Loose`. Ele ignora acentos em todos os idiomas, então o sueco não separaria `Ö` de `O`, e o CA-005 falharia. A implementação usa `collate.IgnoreCase`. O plano foi atualizado nesse ponto antes do código.
- O commit `a501bb8` (`chore: Corrige dependências diretas do go.mod`) foi separado. Ele só move `golang.org/x/text` para os requisitos diretos, como o `go mod tidy` exige.

## Pendências

1. A interface continua em inglês. A troca dos textos por português e o seletor de idioma ficam para a entrega de i18n.
2. Acento só desempata: `Áudio` e `Audio` com o mesmo nome base são ordenados pelo acento, não pelo ID. Não há impacto prático hoje.
