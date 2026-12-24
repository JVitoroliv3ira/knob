# Knob

Interface de terminal (TUI) leve para gerenciar dispositivos de entrada e saída de áudio, sem depender de aplicativos gráficos.

## Estado atual

O Knob abre em tela cheia, com as abas `Outputs` e `Inputs`. Cada aba lista os dispositivos do seu tipo, com nome, estado (`default` e `muted`), volume e barra. A lista acompanha o sistema: mudanças de volume, mudo, padrão, porta e dispositivos conectados ou removidos aparecem em até 1 segundo, inclusive as feitas por outros programas.

- Enquanto a primeira lista não chega, a tela mostra `Loading devices…`. Se o serviço de áudio falha antes disso, o motivo aparece no lugar da lista, e o Knob continua aberto.
- Se o serviço cai depois da primeira lista, a lista continua na tela com o aviso `Updates paused · reconnecting…`. O Knob tenta de novo sozinho, e a lista volta a se atualizar quando o serviço responde.
- `j` e `k` movem a seleção de um dispositivo por vez. Cada aba guarda a sua seleção. Quando a lista não cabe na tela, ela rola e indica quantos dispositivos estão ocultos.
- `Tab` alterna entre as abas.
- `t` alterna entre o tema escuro e o claro. A versão inicial segue o fundo do terminal.
- A tela precisa de pelo menos 60×15. Abaixo disso, um aviso pede o redimensionamento.
- `NO_COLOR` desativa as cores. Nesse caso, `t` não faz nada.
- `q` ou `Ctrl+C` encerram o programa com código 0.
- Uma falha da interface é mostrada em stderr com o prefixo `knob:` e encerra com código 1.

## Requisitos

- [Go](https://go.dev/dl/) 1.26 ou superior.
- [Make](https://www.gnu.org/software/make/).
- Um serviço de áudio PipeWire, com o `pw-dump` no `PATH`. Sem ele, a lista não carrega e a tela mostra o motivo.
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
