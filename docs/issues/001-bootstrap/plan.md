# Plano: bootstrap do projeto

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** criar a TUI mínima, o Makefile, o lint e o workflow que sustentam as próximas entregas.

## Abordagem

`cmd/knob` inicia o Bubble Tea com o modelo de `internal/tui` e converte falhas em código de saída. O Makefile concentra os comandos. O GitHub usa os alvos de teste do Makefile e a action oficial do golangci-lint, com a mesma versão e configuração usadas na máquina.

Alternativas descartadas:

- **Bubble Tea v1:** exigiria uma migração depois, sem benefício para um projeto novo.
- **Exigir o golangci-lint instalado:** cada máquina poderia usar uma versão diferente.
- **Rodar `make lint` no GitHub:** funciona, mas compila a ferramenta quando não há cache. A action baixa o binário pronto e anota os erros no commit.

## Restrições

- `go 1.26.0` no `go.mod`, exigido pela v2 do Bubble Tea e do Lip Gloss.
- `charm.land/bubbletea/v2` v2.4.1 e `charm.land/lipgloss/v2` v2.1.1 são as únicas dependências diretas.
- golangci-lint `v2.16.0`, definido somente em `.golangci-lint-version`.
- Regras: conjunto `standard`, mais `errorlint`, `funlen` (60 linhas, 40 instruções; não vale para `_test.go`) e `gocognit` (15). Formatação com `gofmt` e `goimports`.
- `golangci/golangci-lint-action@v10.0.0` com a versão completa, porque a tag `v10` não existe.
- Textos da interface e código em inglês; documentos e commits em pt-BR.

## Arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `internal/tui/model.go` | `New() tea.Model`, `Init` e `Update` |
| `internal/tui/view.go` | `View() tea.View` |
| `internal/tui/styles.go` | Estilos do Lip Gloss |
| `internal/tui/model_test.go` | Conteúdo da tela e teclas |
| `cmd/knob/main.go` | `run(stderr io.Writer, opts ...tea.ProgramOption) int` e `main` |
| `cmd/knob/main_test.go` | Código de saída e mensagem de erro |
| `Makefile` | Comandos do RF-004 |
| `.golangci.yml`, `.golangci-lint-version` | Regras e versão do lint |
| `.github/workflows/ci.yml` | Jobs `test` e `lint` |
| `README.md` | Apresentação, requisitos e comandos |

`docs/guardrails/testing.md` passa a usar `make check`. `docs/architecture/overview.md` deixa de listar as versões como decisão em aberto.

## Pontos de atenção

- **Sem terminal:** o programa explica a falha e sai com código 1, sem `panic` (task 2).
- **Outras teclas e redimensionamento:** não encerram o programa, mesmo em um terminal de 1×1 (task 1).
- **Erro ao ler a entrada durante o uso:** sai com código 1 e mostra a causa (task 2).
- **Primeira execução do `make lint`:** compila a ferramenta, o que levou cerca de 1 minuto nesta máquina. As seguintes usam o cache.
- **Um problema por linha:** o golangci-lint mostra só um erro por linha. Por isso, cada caso do CA-004 é testado isoladamente (task 3).

## Riscos

- O CA-005 depende de um push, que precisa da autorização do usuário.
- O GitHub usa o Go 1.26.0 do `go.mod`, a versão mínima suportada, que pode ser mais antiga que a local.

## Validação

`make check` em um clone limpo, execução em um pseudoterminal e os dois jobs verdes no GitHub.
