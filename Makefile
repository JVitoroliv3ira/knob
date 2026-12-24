GOLANGCI_LINT_VERSION := $(shell cat .golangci-lint-version)
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
INSTALL_DIR ?= $(HOME)/.local/bin

.DEFAULT_GOAL := help
.PHONY: help build install run test test-race lint fmt check

help: ## Lista os comandos
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "} {printf "  %-10s %s\n", $$1, $$2}'

build: ## Gera o binário ./knob
	go build -o knob ./cmd/knob

install: ## Instala ou atualiza o knob em ~/.local/bin (ou em INSTALL_DIR)
	@GOBIN="$(INSTALL_DIR)" go install ./cmd/knob
	@echo "Knob instalado em $(INSTALL_DIR)/knob"
	@case ":$$PATH:" in \
		*":$(INSTALL_DIR):"*) ;; \
		*) echo "Aviso: $(INSTALL_DIR) não está no PATH. Adicione a pasta para usar o comando knob." ;; \
	esac

run: ## Executa a aplicação
	go run ./cmd/knob

test: ## Roda os testes
	go test ./...

test-race: ## Roda os testes com detector de concorrência
	go test -race ./...

lint: ## Verifica lint e formatação, sem alterar arquivos
	$(GOLANGCI_LINT) run ./...

fmt: ## Corrige a formatação
	$(GOLANGCI_LINT) fmt ./...

check: test test-race lint build ## Roda test, test-race, lint e build
