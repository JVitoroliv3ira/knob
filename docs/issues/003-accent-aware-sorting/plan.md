# Plano: ordenação com acentos e idioma configurável

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** ordenar os dispositivos pelas regras do idioma informado por quem consulta, com português do Brasil como padrão.

## Abordagem

`ListDevices` recebe o idioma como `language.Tag`. O valor zero significa português do Brasil. `finishDevices` cria um `collate.Collator` por consulta e o usa para comparar os nomes.

    func ListDevices(ctx context.Context, lang language.Tag) ([]Device, error)

    audio.ListDevices(ctx, language.Tag{})   // português do Brasil
    audio.ListDevices(ctx, language.Swedish) // outro idioma

Alternativas descartadas:

- **Comparação à mão com tabela de acentos:** exigiria manter uma tabela e as exceções de cada idioma.
- **Configuração global:** estado global mutável, que o `AGENTS.md` proíbe. A preferência entrará depois, em `cmd/knob`, e será repassada como argumento.
- **`collate.Loose`:** ignora acentos em todos os idiomas, então o sueco não colocaria `Ö` depois de `Z` e o CA-005 falharia. Usa-se `collate.IgnoreCase`, que ignora só a caixa.

## Dependência

`golang.org/x/text` v0.43.0, justificada na spec. Ela sobe `golang.org/x/sync` de v0.22.0 para v0.24.0, como dependência indireta. A versão já está no cache local e declara `go 1.26.0`, igual ao projeto.

## Arquivos

| Arquivo | Mudança |
| --- | --- |
| `internal/audio/discovery.go` | `ListDevices`, `listDevices` e `finishDevices` recebem o idioma; `compareDevices` usa o `Collator` |
| `internal/audio/discovery_test.go` | Novos cenários de idioma e chamadas com o idioma |
| `internal/audio/pipewire_decode_test.go` | Nova ordem esperada na resposta real |
| `go.mod`, `go.sum` | Nova dependência |
| `docs/architecture/audio.md` | Regra de ordem e de idioma |

## Interface

    func newCollator(lang language.Tag) *collate.Collator   // zero value -> pt-BR
    func finishDevices(endpoints []endpoint, lang language.Tag) []Device
    func compareDevices(collator *collate.Collator, a, b Device) int

`newCollator` troca o valor zero por `language.BrazilianPortuguese`. `compareDevices` compara o tipo, depois o nome com `CompareString`, depois o ID.

## Riscos

- A biblioteca usa a tabela CLDR 23. Para português e sueco isso basta, e o CA-005 confirma.
- O `Collator` não pode ser usado em paralelo. Como cada consulta cria o seu, não há compartilhamento.

## Validação

`make check` e uma consulta manual somente de leitura, com um programa temporário apagado em seguida, para conferir que `Áudio interno` aparece antes de `HDA NVidia`.
