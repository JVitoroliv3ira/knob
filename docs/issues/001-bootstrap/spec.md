# Spec: bootstrap do projeto

## Contexto

O repositório tem só licença, instruções, guardrails e guias de arquitetura. Os guardrails são apenas texto: nada impede que um teste quebrado ou um código fora do padrão chegue à `main`.

## Objetivo

Ter um Knob que abre e fecha, com a mesma validação na máquina e no GitHub.

## Requisitos

- **RF-001:** `knob` abre em tela cheia e mostra o nome `Knob` e o atalho `q quit`.
- **RF-002:** `q` e `Ctrl+C` encerram o programa com código 0 e restauram o terminal.
- **RF-003:** se a interface falhar, o erro vai para stderr com o prefixo `knob:` e o código de saída é 1.
- **RF-004:** o Makefile oferece os comandos abaixo.

| Comando | Faz |
| --- | --- |
| `make` ou `make help` | Lista os comandos |
| `make build` | Gera o binário `./knob` |
| `make run` | Executa a aplicação |
| `make test` | Roda os testes |
| `make test-race` | Roda os testes com detector de concorrência |
| `make lint` | Verifica lint e formatação, sem alterar arquivos |
| `make fmt` | Corrige a formatação |
| `make check` | Roda `test`, `test-race`, `lint` e `build` |

- **RF-005:** o GitHub executa testes e lint em todo push na `main`, como verificações separadas.
- **RF-006:** o lint barra erros ignorados, código morto, funções grandes ou complexas demais e arquivos mal formatados.

## Fora de escopo

Acesso ao áudio, abas, argumentos de linha de comando, releases, empacotamento, cobertura mínima e proteção da branch no GitHub.

## Critérios de aceite

- **CA-001:** em um terminal real, o programa mostra `Knob` e fecha com `q` e com `Ctrl+C`, com código 0.
- **CA-002:** uma falha da interface, como a falta de um terminal, gera mensagem em stderr e código 1.
- **CA-003:** `make check` passa em um clone limpo, só com Go, Make e um compilador C (exigido pelo `-race`).
- **CA-004:** `make lint` falha com um arquivo mal formatado, com um erro ignorado e com uma função de mais de 60 linhas.
- **CA-005:** os jobs de teste e lint passam no GitHub.
