# Camada de interface

`internal/tui` segue The Elm Architecture (TEA), com o Bubble Tea.

## Papéis

| Parte | Faz | Não faz |
| --- | --- | --- |
| Model | Guarda o estado da interface | Guardar texto já renderizado |
| Update | Recebe mensagens e devolve o novo estado | Executar I/O ou bloquear |
| Commands | Executam operações externas e devolvem mensagens | Alterar o Model diretamente |
| View | Transforma o estado em texto | Alterar estado ou consultar o sistema |

## Regras

- Toda chamada à camada de áudio acontece em um `tea.Cmd`, e seu resultado volta como mensagem.
- Represente carregamento, sucesso e falha como estados explícitos.
- Calcule o layout em funções puras, separadas da aplicação de estilos.
- Concentre os estilos do Lip Gloss em um só lugar.
- Remova sequências de controle dos textos vindos do sistema antes de exibi-los.
- Meça textos pela largura exibida no terminal, não por bytes ou caracteres.
- Não use apenas cor para transmitir informação.
- Toda ação precisa funcionar pelo teclado, e sair deve ser sempre possível.

## Testes

- Teste o Update enviando mensagens e verificando o comportamento resultante.
- Teste a View pelo conteúdo relevante, evitando comparar a tela inteira.
- Substitua a camada de áudio por um fake simples.

## Tela

A tela tem quatro regiões, de cima para baixo: nome na linha 1, abas na linha 3, conteúdo da linha 5 até a penúltima e rodapé na última. O nome e o rodapé ficam na margem esquerda. As abas e o conteúdo ficam em um bloco central de até 72 colunas, com uma coluna de margem. O conteúdo que não cabe é cortado.

## Tamanho mínimo

O mínimo é de 60×15. Abaixo dele, `composeNotice` substitui a tela pelo aviso centralizado, com o tamanho atual. Antes da primeira `tea.WindowSizeMsg`, a tela fica vazia.

## Tema e cores

- `theme.go` define duas variantes, escura (padrão) e clara, com fundo, texto, destaque e secundário.
- `Init` pede o fundo do terminal com `tea.RequestBackgroundColor`. A resposta escolhe a variante inicial, e nenhuma espera por ela. Depois de `t`, a escolha do usuário prevalece sobre respostas posteriores.
- As cores só entram após `tea.ColorProfileMsg` com perfil acima de `colorprofile.ASCII`. Sem cores, `newStyles` mantém só o negrito, a View não define fundo nem texto, `t` não faz nada e o atalho some do rodapé e do aviso.
- A View define `BackgroundColor` e `ForegroundColor`. O Bubble Tea restaura as cores do terminal ao sair.

## Atualização ao vivo

- `Init` pede o fundo do terminal e espera a primeira atualização, em um único lote. Cada `updateMsg` devolve um `tea.Cmd` que lê a próxima atualização do canal. Um canal fechado encerra a espera sem mensagem.
- O Model tem três estados, `loading` (o zero value), `ready` e `failed`, e a flag `paused`. Antes da primeira lista, a tela mostra `Loading devices…`, sem número nas abas.
- Com `ready`, cada aba recebe os seus dispositivos na ordem devolvida pela camada de áudio. As abas mostram a contagem, como `[Outputs 2]`. Uma aba sem dispositivos mostra `No output devices` ou `No input devices`. Uma aba vazia também conta como lista.
- Uma falha com lista na tela liga `paused` e mantém o estado `ready`: as listas continuam, e a primeira linha mostra `Knob` e `Updates paused · reconnecting…` em Erro. Uma lista nova desliga o aviso. Sem lista, a falha leva a `failed`.
- Com `failed`, a tela mostra o título, a orientação do erro, quando há uma conhecida, e a causa em até 3 linhas. O erro é reconhecido com `errors.Is`, nunca pelo texto. Outra falha troca a causa, e uma lista substitui a tela de falha.
- `run` em `cmd/knob` cancela o contexto da camada de áudio ao sair e lê o canal até ele fechar, para que nenhum processo fique para trás.

## Seleção e rolagem

- `list` guarda os dispositivos de uma aba e o índice selecionado. A primeira lista seleciona o padrão, ou o primeiro. Nas listas seguintes, a seleção continua no mesmo ID. Se o dispositivo sumiu, ela fica na mesma posição, limitada ao último.
- O Model guarda a seleção de cada aba. Ela sobrevive à troca de aba, ao resize e ao aviso de tamanho.
- A rolagem não guarda posição. `visibleWindow` calcula a janela a cada quadro, a partir da seleção e da altura do conteúdo (`size.contentRows`). Só entram dispositivos inteiros, e `hiddenLabel` diz quantos ficam acima e abaixo, na última linha do conteúdo.
- `j`/`k` não fazem nada durante o carregamento, em uma aba vazia ou com o aviso de tamanho na tela.

## Cores da lista

- A barra vai até 100% na cor Nível. Acima de 100%, ela passa em gradiente de Nível para Erro, com `lipgloss.Blend1D`, e a porcentagem mostra o valor real.
- Um dispositivo mudo usa Secundário na barra, em qualquer volume. Um mudo desconhecido usa a cor normal, porque não se sabe se está mudo.
- O nome selecionado usa Destaque, os demais Texto, e o estado Secundário. O título da falha usa Erro.
- Sem cores, a barra e o título continuam legíveis: a porcentagem informa o excesso acima de 100%.
- O contraste de Nível, Erro e de todos os 63 tons do gradiente é testado em `TestPaletteContrast`, com pelo menos 4,5:1.

## Teclas

| Tecla | Ação | Quando |
| --- | --- | --- |
| `Tab` | Alterna a aba | Fora do aviso |
| `j`, `k` | Move a seleção | Com dispositivos listados, fora do aviso |
| `t` | Alterna o tema | Sempre, com cores |
| `q`, `Ctrl+C` | Sair | Sempre |

`h`/`l` não fazem nada. Não há teclas para o início ou o fim da lista.
