# Guardrails de código

## Design

- Cada função faz uma coisa. Se ela mistura cálculo, estado e renderização, divida.
- Não mantenha código morto, camadas de compatibilidade ou abstrações sem uso atual.
- Crie uma interface somente quando houver um consumidor que precise dela, e declare-a no pacote consumidor.
- Use tipos nomeados para estados do domínio, em vez de índices como `0` e `1`.
- Não use estado global mutável.
- Respeite as dependências entre pacotes definidas em [Visão geral da arquitetura](../architecture/overview.md).

## Erros

- Adicione contexto ao propagar um erro: `fmt.Errorf("list devices: %w", err)`.
- Nunca descarte um erro em silêncio.
- Não use `panic` para falhas esperadas, como serviço de áudio indisponível.

## Comentários e formatação

- Comente o motivo de uma decisão, não o que a linha já diz.
- Todo código Go passa por `gofmt`, com imports separados entre biblioteca padrão e demais pacotes.

## Dependências

- Prefira a biblioteca padrão.
- Toda dependência nova precisa de justificativa no `plan.md` e da aprovação do usuário.
