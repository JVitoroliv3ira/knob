# Knob

Interface de terminal (TUI) leve para gerenciar dispositivos de entrada e saída de áudio, sem depender de aplicativos gráficos.

## Estado atual

O Knob abre em tela cheia, com as abas `Outputs` e `Inputs`, cada uma com um texto provisório. A camada de áudio já descobre os dispositivos de entrada e saída pelo PipeWire, mas a tela ainda não os mostra.

- `Tab` alterna entre as abas.
- `t` alterna entre o tema escuro e o claro. A versão inicial segue o fundo do terminal.
- A tela precisa de pelo menos 60×15. Abaixo disso, um aviso pede o redimensionamento.
- `NO_COLOR` desativa as cores. Nesse caso, `t` não faz nada.
- `q` ou `Ctrl+C` encerram o programa com código 0.
- Uma falha da interface é mostrada em stderr com o prefixo `knob:` e encerra com código 1.

## Requisitos

- [Go](https://go.dev/dl/) 1.26 ou superior.
- [Make](https://www.gnu.org/software/make/).
- Um compilador C, usado pelos testes com `-race`.

## Comandos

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

O lint usa a versão do golangci-lint definida em `.golangci-lint-version`, baixada automaticamente na primeira execução.

## Documentação

O processo de desenvolvimento e as decisões estão em [AGENTS.md](AGENTS.md) e em [docs](docs).
