# Plano: instalação com `make install`

> **Para agentes:** use `superpowers:executing-plans` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

## Abordagem

O alvo `install` roda `go install ./cmd/knob` com `GOBIN` igual a `INSTALL_DIR`. O Go cria a pasta e só grava o executável depois de compilar, o que atende o RF-001 e o RF-004 sem código próprio.

    INSTALL_DIR ?= $(HOME)/.local/bin

    install: ## Instala o knob em ~/.local/bin (ou em INSTALL_DIR)

Depois de instalar, o alvo compara `INSTALL_DIR` com cada item do `PATH` e mostra o aviso se ela não estiver lá.

Alternativas descartadas:

- **`go install` sem `GOBIN`:** grava em `~/go/bin`, que muitas vezes não está no `PATH`.
- **`/usr/local/bin`:** exige `sudo`.
- **`build` seguido de `cp`:** falha com `Text file busy` se o Knob estiver aberto durante a atualização.

## Arquivos

| Arquivo | Mudança |
| --- | --- |
| `Makefile` | `INSTALL_DIR` e alvo `install` |
| `README.md` | Seção "Instalação" e linha na tabela de comandos |

Nenhum código Go muda, e não há dependência nova.

## Riscos

- **`INSTALL_DIR` relativo:** o Go recusa com `GOBIN must be an absolute path`. A mensagem é clara, então não há tratamento próprio.
- **Pasta com espaços no nome:** o alvo usa aspas, e a task 1 testa esse caso.

## Validação

O Makefile não tem testes automatizados. A verificação usa pastas temporárias e, no fim, a instalação real, que substitui o `~/.local/bin/knob` atual.
