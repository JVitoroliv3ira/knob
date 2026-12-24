GOLANGCI_LINT_VERSION := $(shell cat .golangci-lint-version)
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.DEFAULT_GOAL := help
.PHONY: help build run test test-race lint fmt check

help: ## Lista os comandos
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "} {printf "  %-10s %s\n", $$1, $$2}'

build: ## Gera o binário ./knob
	go build -o knob ./cmd/knob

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
