# Spec: ordenação de dispositivos com acentos

## Contexto

A entrega 002 ordena os dispositivos pelo código de cada caractere. Por isso `Áudio interno` aparece depois de `soundcore Space Q45`, o que não é a ordem que uma pessoa espera em português. O RF-003 da 002 diz só "ordenado por nome", sem definir a comparação.

O Knob vai ganhar i18n. A ordenação precisa, então, poder seguir o idioma escolhido, e não só o português.

## Objetivo

Ordenar os dispositivos de cada grupo pelas regras de um idioma, com português do Brasil como padrão, e deixar o idioma informado por quem consulta, para que a configuração entre depois sem mudar a camada de áudio.

## Requisitos

- **RF-001:** o RF-003 da entrega 002 passa a usar a comparação do idioma. A letra base decide a posição, e maiúsculas e minúsculas não a alteram. Acentos só desempatam nomes com a mesma letra base.
- **RF-002:** nomes que ficam iguais nessa comparação são desempatados pelo ID, como já acontece.
- **RF-003:** a ordem continua separando saídas de entradas, com saídas primeiro (RF-003 da 002, sem mudança nessa parte).
- **RF-004:** quem consulta informa o idioma da ordenação. Sem idioma informado, vale o português do Brasil. O idioma muda só a ordem, nunca os nomes nem os outros dados.

## Dependência

- `golang.org/x/text`, para a comparação do idioma. Implementar essas regras à mão exigiria uma tabela própria de caracteres e de exceções do idioma, que o projeto teria de manter. A biblioteca é mantida pela equipe do Go e cobre essas regras. O plano registra o motivo e a aprovação, como exige o `AGENTS.md`.

## Fora de escopo

- Escolha do idioma pelo usuário e arquivo de configuração. Entram na entrega de i18n.
- Tradução dos textos da interface.
- Opção de ordenação escolhida pelo usuário.
- Mudanças na mensagem de erro ou no nome exibido.

## Critérios de aceite

- **CA-001:** `Áudio interno` vem antes de `soundcore Space Q45` na mesma direção. (RF-001)
- **CA-002:** dois dispositivos da mesma direção cujos nomes são iguais na comparação, como `Fone` e `fone`, são ordenados pelo ID. (RF-002)
- **CA-003:** as saídas continuam antes das entradas em qualquer ordem de nome. (RF-003)
- **CA-004:** `make check` passa com a nova dependência no `go.mod` e no `go.sum`. (RF-001 e dependência)
- **CA-005:** a mesma lista com `Öl` e `Zeta` é ordenada como `Öl`, `Zeta` em português e como `Zeta`, `Öl` em sueco. Sem idioma informado, vale o português. (RF-004)
