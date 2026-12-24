# Tasks: bootstrap do projeto

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados.

## Task 1: interface mínima

**Arquivos:** `go.mod`, `go.sum`, `internal/tui/{model,view,styles}.go`, `internal/tui/model_test.go`

**Produz:** `tui.New() tea.Model`

- [x] Criar o módulo `github.com/JVitoroliv3ira/knob` com `go 1.26.0` e as duas dependências do plano.
- [x] Escrever `TestViewShowsNameAndQuitShortcut`: `New().View()` tem `Content` com `Knob` e `q quit`, e `AltScreen` verdadeiro.
- [x] Escrever `TestQuitKeys`, orientado a tabela, verificando se o comando devolvido por `Update` produz `tea.QuitMsg`:

| Mensagem | Encerra |
| --- | --- |
| `tea.KeyPressMsg{Code: 'q', Text: "q"}` | Sim |
| `tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}` | Sim |
| `tea.KeyPressMsg{Code: 'x', Text: "x"}` | Não |
| `tea.WindowSizeMsg{Width: 1, Height: 1}` | Não |

- [x] Rodar `go test ./internal/tui` e confirmar a falha por `New` não existir.
- [x] Implementar `New`, `Init`, `Update` e `View`, com o título em negrito definido em `styles.go`.
- [x] Rodar `go test ./internal/tui` e confirmar que passa.
- [x] Commit: `feat: Adiciona interface mínima`

## Task 2: executável

**Arquivos:** `cmd/knob/main.go`, `cmd/knob/main_test.go`

**Consome:** `tui.New() tea.Model`

**Produz:** `run(stderr io.Writer, opts ...tea.ProgramOption) int`

- [ ] Escrever `TestRunQuits`: com `tea.WithInput` contendo `q` e, em outro caso, `\x03`, `run` devolve 0 e não escreve em stderr.
- [ ] Escrever `TestRunReportsFailure`: com um leitor que devolve o erro `input lost`, `run` devolve 1, e stderr começa com `knob: ` e contém `input lost`.
- [ ] Usar `tea.WithOutput(io.Discard)` e `tea.WithContext` com limite de 5 segundos nos testes, para que uma falha não os deixe travados.
- [ ] Rodar `go test ./cmd/knob` e confirmar a falha por `run` não existir.
- [ ] Implementar `run`; `main` chama `os.Exit(run(os.Stderr))`.
- [ ] Rodar `go test ./...` e confirmar que passa.
- [ ] Executar em um pseudoterminal: a tela mostra `Knob`, `q` e `Ctrl+C` saem com código 0 e a tela alternativa é fechada (CA-001).
- [ ] Executar sem terminal: a mensagem começa com `knob:` e o código é 1 (CA-002).
- [ ] Commit: `feat: Adiciona executável knob`

## Task 3: Makefile e lint

**Arquivos:** `Makefile`, `.golangci.yml`, `.golangci-lint-version`

**Produz:** os comandos do RF-004

- [ ] Criar `.golangci-lint-version` com `v2.16.0` e `.golangci.yml` (`version: "2"`) com as regras do plano.
- [ ] Criar o Makefile com `help` como alvo padrão. O lint roda `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@<versão>`, com a versão lida do arquivo: `run ./...` em `lint` e `fmt ./...` em `fmt`.
- [ ] Validar a configuração com `golangci-lint config verify`.
- [ ] Rodar `make help` e `make check` e confirmar que passam.
- [ ] Em cópias temporárias fora do repositório, confirmar que `make lint` falha isoladamente para (CA-004):
  - indentação com espaços: `gofmt`;
  - retorno de `os.Remove` ignorado: `errcheck`;
  - função de mais de 60 linhas: `funlen`.
- [ ] Confirmar que `make fmt` corrige o primeiro caso.
- [ ] Commit: `chore: Adiciona Makefile e configuração de lint`

## Task 4: workflow do GitHub

**Arquivos:** `.github/workflows/ci.yml`

**Consome:** `make test`, `make test-race`, `make build` e `.golangci-lint-version`

- [ ] Criar o workflow `CI`, acionado por push na `main`, com `permissions: contents: read`.
- [ ] Job `test`: `actions/checkout@v7`, `actions/setup-go@v7` com `go-version-file: go.mod`, `make test`, `make test-race` e `make build`.
- [ ] Job `lint`: mesmas duas actions e `golangci/golangci-lint-action@v10.0.0` com `version-file: .golangci-lint-version`.
- [ ] Rodar `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12` e confirmar que não há erros.
- [ ] Commit: `ci: Adiciona validação de testes e lint`

## Task 5: documentação e conclusão

**Arquivos:** `README.md`, `docs/guardrails/testing.md`, `docs/guardrails/agent.md`, `docs/architecture/overview.md`, `status.md`

- [ ] Criar o README em pt-BR com o que é o Knob, o estado atual, os requisitos (Go 1.26, Make e compilador C) e os comandos.
- [ ] Trocar a lista de comandos de validação em `testing.md` por `make check`.
- [ ] Incluir `ci` nos tipos de commit de `agent.md`.
- [ ] Remover as versões das dependências das decisões em aberto de `overview.md`.
- [ ] Rodar `make check` em um clone limpo em diretório temporário (CA-003).
- [ ] Escrever `status.md` com os critérios atendidos e o CA-005 pendente.
- [ ] Commit: `docs: Conclui bootstrap do projeto`
- [ ] Pedir autorização para o push, confirmar os dois jobs no GitHub e atualizar `status.md` (CA-005).
