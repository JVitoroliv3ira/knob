# Knob

Interface de terminal (TUI) leve para gerenciar dispositivos de entrada e saída de áudio, sem depender de aplicativos gráficos.

## Estado atual

O Knob abre em tela cheia, em inglês ou português do Brasil, com as abas `Outputs` e `Inputs`. Os textos citados aqui são os da versão em inglês. Cada aba lista os dispositivos do seu tipo, com nome, estado (`default` e `muted`), volume e barra. A lista acompanha o sistema: mudanças de volume, mudo, padrão, porta e dispositivos conectados ou removidos aparecem em até 1 segundo, inclusive as feitas por outros programas.

- Enquanto a primeira lista não chega, a tela mostra `Loading devices…`. Se o serviço de áudio falha antes disso, o motivo aparece no lugar da lista, e o Knob continua aberto.
- Se o serviço cai depois da primeira lista, a lista continua na tela com o aviso `Updates paused · reconnecting…`. O Knob tenta de novo sozinho, e a lista volta a se atualizar quando o serviço responde.
- `j` e `k` movem a seleção de um dispositivo por vez. Cada aba guarda a sua seleção. Quando a lista não cabe na tela, ela rola e indica quantos dispositivos estão ocultos.
- `Tab` alterna entre as abas.
- `h` e `l` mudam em 5 pontos o volume da saída ou o ganho da entrada selecionada, com limite de 0% e 150%. A tela mostra o valor depois que o sistema confirma a mudança, em até 1 segundo. Segurar a tecla envia todos os toques, respeitando o limite.
- `m` silencia o dispositivo selecionado, ou o reativa se ele já estiver mudo. A tela mostra o estado depois que o sistema confirma a mudança.
- `d` torna o dispositivo selecionado o padrão da sua aba, na saída ou na entrada. A escolha é gravada no sistema, e continua depois que o Knob fecha. A marca `default` só muda quando o sistema confirma a troca.
- Se uma mudança falha, a primeira linha mostra `Could not change volume`, `Could not mute`, `Could not unmute` ou `Could not set default`, com a causa. A próxima tecla apaga o aviso.
- `t` alterna entre o tema escuro e o claro. A versão inicial segue o fundo do terminal.
- `i` alterna entre inglês e português do Brasil. Sem uma escolha salva, o Knob segue o idioma do sistema (`LC_ALL`, `LC_MESSAGES` ou `LANG`): português se for português, e inglês nos demais casos.
- A tela precisa de pelo menos 60×15. Abaixo disso, um aviso pede o redimensionamento.
- `NO_COLOR` desativa as cores. Nesse caso, `t` não faz nada.
- `q` ou `Ctrl+C` encerram o programa com código 0.
- Uma falha da interface é mostrada em stderr com o prefixo `knob:` e encerra com código 1.

## Configuração

A escolha feita com `i` fica em `$XDG_CONFIG_HOME/knob/config.json`, ou em `~/.config/knob/config.json` sem a variável:

```json
{
  "language": "pt-BR"
}
```

Os valores aceitos são `en` e `pt-BR`. O arquivo só é criado quando você troca o idioma. Se ele for inválido, o Knob abre no idioma do sistema e mostra o motivo na primeira linha. Para voltar a seguir o sistema, apague o arquivo.

## Requisitos

- [Go](https://go.dev/dl/) 1.26 ou superior.
- [Make](https://www.gnu.org/software/make/).
- Um serviço de áudio PipeWire, com o `pw-dump` no `PATH`. Sem ele, a lista não carrega e a tela mostra o motivo.
- Para alterar volume, o `pactl` no `PATH`, com o `pipewire-pulse` ativo. Sem ele, a lista continua funcionando e só as alterações falham, com o nome da ferramenta no aviso.
- Um compilador C, usado pelos testes com `-race`.

## Instalação

Na pasta do projeto, rode:

```sh
make install
```

O comando compila o código atual e grava o executável em `~/.local/bin/knob`, sem `sudo`. Se essa pasta estiver no `PATH`, `knob` funciona em qualquer terminal. Se não estiver, o comando avisa.

- **Atualizar:** rode `make install` de novo. O programa instalado não acompanha as mudanças do código sozinho.
- **Instalar em outra pasta:** use um caminho absoluto, como em `make install INSTALL_DIR=/outra/pasta`.
- **Remover:** `rm ~/.local/bin/knob`. O idioma salvo continua em `~/.config/knob`, que também pode ser apagada.

## Comandos

| Comando | Faz |
| --- | --- |
| `make` ou `make help` | Lista os comandos |
| `make build` | Gera o binário `./knob` |
| `make install` | Instala ou atualiza o `knob` em `~/.local/bin` |
| `make run` | Executa a aplicação |
| `make test` | Roda os testes |
| `make test-race` | Roda os testes com detector de concorrência |
| `make lint` | Verifica lint e formatação, sem alterar arquivos |
| `make fmt` | Corrige a formatação |
| `make check` | Roda `test`, `test-race`, `lint` e `build` |

O lint usa a versão do golangci-lint definida em `.golangci-lint-version`, baixada automaticamente na primeira execução.

## Documentação

O processo de desenvolvimento e as decisões estão em [AGENTS.md](AGENTS.md) e em [docs](docs).
