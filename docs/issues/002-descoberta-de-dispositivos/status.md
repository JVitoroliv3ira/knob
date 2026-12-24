# Status: descoberta de dispositivos de áudio

**Resultado:** `audio.ListDevices` devolve entradas e saídas com nome legível, tipo, volume, padrão e mudo, lidos do PipeWire com `pw-dump`, em somente leitura. `make check` passa.

## Critérios

- **CA-001:** atendido. Testes com resposta real reduzida (saídas, entradas, classe virtual e portas de monitor, que são ignoradas) comparam os seis dados de cada dispositivo.
- **CA-002:** atendido. Testes de nome com acento, nome repetido com e sem porta e cada alternativa de nome ausente.
- **CA-003:** atendido. Testes de volume acima de 100%, canais diferentes, mudo com volume e padrão ausente da lista.
- **CA-004:** atendido. Volume, mudo e padrão desconhecidos resultam em `nil`, nunca em `0` ou `false`.
- **CA-005:** atendido. Testes de lista vazia, cancelamento pelo chamador, tempo esgotado (com `testing/synctest`) e cada falha, sem lista parcial.
- **CA-006:** atendido, com observação. Verificação manual somente de leitura: volumes 40, 87, 59 e 100 batem com `pactl list`, não há dispositivo mudo e os padrões batem com `wpctl status`. Nomes acentuados aparecem também com `LC_ALL=C`. Veja a pendência 1.
- **CA-007:** atendido. `make check` saiu com código 0.
- **CA-008:** atendido. `go doc -all ./internal/audio` não cita PipeWire, `pw-dump`, JSON, `pactl` nem `wpctl`.

## Desvios

- `listDevices` foi escrita junto com seus testes, sem ter sido vista falhando antes. Os testes de `TestRunCommand` e `TestFinishDevices` falharam antes da implementação.
- O fixture não tem a saída virtual sem aparelho. Esse caso está coberto por testes inline em `TestDecodeDumpName` e `TestDecodeDumpClasses`.
- Dois testes tiveram a complexidade reduzida com funções auxiliares, para passar no lint sem afrouxar a regra (commit `653ffc7`).

## Pendências

1. Decidido: o fone Bluetooth aparece como entrada, como o `pactl` o lista. O comportamento atual foi mantido, sem mudança de código. Revisto na entrega 004/02: os nós de loopback do Bluetooth, incluindo o microfone do fone, ficam de fora, por decisão do usuário (ver [camada de áudio](../../architecture/audio.md#dispositivos)).
2. Resolvida na entrega 003: a ordem segue as regras do idioma (padrão: português do Brasil).
3. A tela ainda não mostra os dispositivos. Isso fica para a próxima entrega.
