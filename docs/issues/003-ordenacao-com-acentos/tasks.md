# Tasks: ordenação com acentos e idioma configurável

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados.

## Task 1: ordenação por idioma

**Arquivos:** `internal/audio/discovery.go`, `internal/audio/discovery_test.go`, `internal/audio/pipewire_decode_test.go`, `go.mod`, `go.sum`

**Consome:** `endpoint`, `Device`

**Produz:**

- `finishDevices(endpoints []endpoint, lang language.Tag) []Device`
- `ListDevices(ctx context.Context, lang language.Tag) ([]Device, error)`

- [x] Acrescentar um campo `lang language.Tag` a `TestFinishDevices` e os cenários:

| Cenário | Idioma | Entrada | Resultado |
| --- | --- | --- | --- |
| Acento não separa a letra base | padrão | Saídas `Zeta`, `Áudio interno`, `soundcore` | `Áudio interno`, `soundcore`, `Zeta` |
| Caixa não muda a posição | padrão | Saídas `fone` (ID `output:b`), `Fone` (ID `output:a`) | `output:a`, `output:b` |
| Saída antes de entrada | padrão | Entrada `Áudio`, saída `Zeta` | `Zeta` (saída), `Áudio` (entrada) |
| Português | pt-BR | Saídas `Zeta`, `Öl` | `Öl`, `Zeta` |
| Sueco | sueco | Saídas `Zeta`, `Öl` | `Zeta`, `Öl` |
| Padrão é português | valor zero | Saídas `Zeta`, `Öl` | `Öl`, `Zeta` |

- [x] Rodar `go test ./internal/audio` e confirmar a falha por `finishDevices` não aceitar o idioma.
- [x] `go get golang.org/x/text@v0.43.0` e implementar `newCollator`, `compareDevices` com o `Collator` e a nova assinatura de `finishDevices`, `listDevices` e `ListDevices`. Atualizar as chamadas existentes com o idioma padrão.
- [x] Atualizar `TestDecodeDumpRealResponse`: saídas `Áudio interno`, `HDA NVidia`, `soundcore Space Q45`; entradas `Áudio interno`, `HyperX SoloCast`, `soundcore Space Q45`.
- [x] Rodar `go test ./internal/audio` e confirmar que passa.
- [x] Commit: `feat: Ordena dispositivos pelas regras do idioma`

## Task 2: conclusão

**Arquivos:** `docs/architecture/audio.md`, `docs/issues/003-ordenacao-com-acentos/status.md`, `docs/issues/002-descoberta-de-dispositivos/status.md`

- [ ] Atualizar `docs/architecture/audio.md` com a regra de ordem e de idioma.
- [ ] Rodar `make check` (CA-004) e `go mod tidy -diff`, que deve estar vazio.
- [ ] Rodar um programa temporário com `ListDevices` e apagá-lo em seguida, conferindo que `Áudio interno` aparece antes de `HDA NVidia`.
- [ ] Escrever `status.md` da 003 e marcar a pendência 2 da 002 como resolvida.
- [ ] Commit: `docs: Conclui ordenação com acentos`
