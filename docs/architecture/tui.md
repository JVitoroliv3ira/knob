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

A tela tem cinco regiões, de cima para baixo: nome, abas, conteúdo, ações e rodapé. O nome fica na linha 1, as ações na penúltima e o rodapé na última, sempre na margem esquerda.

As abas, uma linha vazia e o conteúdo formam um bloco de até 72 colunas, com uma coluna de margem, centralizado na horizontal e na vertical. `size.blockTop` calcula a linha das abas a cada quadro, e a linha ímpar sobra embaixo. Com a lista na tela, a altura usada é a da maior aba (`reservedRows`), para que `Tab` não mova o bloco. No carregamento e na falha, vale a altura do texto. O conteúdo vai até `size.contentRows` linhas, e o que não cabe é cortado. Com ele cheio, as abas ficam na linha 3.

A linha de ações mostra as teclas que funcionam no dispositivo selecionado, como `h/l volume` ou `h/l gain`, e fica vazia quando nenhuma funciona. A de navegação continua no rodapé.

## Tamanho mínimo

O mínimo é de 60×15. Abaixo dele, `composeNotice` substitui a tela pelo aviso centralizado, com o tamanho atual. Antes da primeira `tea.WindowSizeMsg`, a tela fica vazia.

## Tema e cores

- `theme.go` define duas variantes, escura (padrão) e clara, com fundo, texto, destaque e secundário.
- `Init` pede o fundo do terminal com `tea.RequestBackgroundColor`. A resposta escolhe a variante inicial, e nenhuma espera por ela. Depois de `t`, a escolha do usuário prevalece sobre respostas posteriores.
- As cores só entram após `tea.ColorProfileMsg` com perfil acima de `colorprofile.ASCII`. Sem cores, `newStyles` mantém só o negrito, a View não define fundo nem texto, `t` não faz nada e o atalho some do rodapé e do aviso.
- A View define `BackgroundColor` e `ForegroundColor`. O Bubble Tea restaura as cores do terminal ao sair.

## Idioma

- O Model guarda o idioma (`lang`), e o zero value é inglês. Todo texto vem de `i18n.Message` a cada quadro, então `i` muda a tela inteira na hora. Nenhum texto visível fica fixo no código, exceto `Knob`.
- Os textos ficam em `internal/i18n/locales`, um arquivo por idioma. Um teste falha se uma chave ou um campo, como `{{.Count}}`, existir em um só.
- As causas das falhas não são traduzidas: vêm do sistema.
- `i` funciona em qualquer estado e pede a gravação em um comando. O idioma muda mesmo se ela falhar.
- A resposta da gravação é comparada com `languageSeq`, e não com `commandSeq`, que também cresce com volume, mudo e padrão.
- `Falha ao salvar o idioma` e `Falha ao ler a configuração`, esta na abertura, usam o mesmo aviso das falhas de alteração: a próxima tecla os apaga, e `Updates paused` tem prioridade.

## Atualização ao vivo

- `Init` pede o fundo do terminal e espera a primeira atualização, em um único lote. Cada `updateMsg` devolve um `tea.Cmd` que lê a próxima atualização do canal. Um canal fechado encerra a espera sem mensagem.
- O Model tem três estados, `loading` (o zero value), `ready` e `failed`, e a flag `paused`. Antes da primeira lista, a tela mostra `Loading devices…`, sem número nas abas.
- Com `ready`, cada aba recebe os seus dispositivos na ordem devolvida pela camada de áudio. As abas mostram a contagem, como `[Outputs 2]`. Uma aba sem dispositivos mostra `No output devices` ou `No input devices`. Uma aba vazia também conta como lista.
- Uma falha com lista na tela liga `paused` e mantém o estado `ready`: as listas continuam, e a primeira linha mostra `Knob` e `Updates paused · reconnecting…` em Erro. Uma lista nova desliga o aviso. Sem lista, a falha leva a `failed`.
- Com `failed`, a tela mostra o título, a orientação do erro, quando há uma conhecida, e a causa em até 3 linhas. O erro é reconhecido com `errors.Is`, nunca pelo texto. Outra falha troca a causa, e uma lista substitui a tela de falha.
- `run` em `cmd/knob` cancela o watch ao sair, lê o canal até ele fechar e só então espera as alterações em andamento (`changes`). Elas não usam o contexto do watch, porque precisam terminar depois que ele para. Uma alteração pedida depois do encerramento é recusada.

## Alterações em andamento

- `h` e `l` mudam o volume, ou o ganho na aba `Inputs`, do dispositivo selecionado no momento do toque. `m` faz o mesmo com o mudo, e `d` torna o dispositivo o padrão da sua direção. O estado é guardado por ID, então a seleção e a aba podem mudar sem desviar a alteração.
- Mudo e padrão usam `request[T]` (`request.go`): um valor desejado, um valor enviado e um número de comando. O que muda é só a chave: o mudo guarda um `bool`, e o padrão, o ID do dispositivo. O padrão tem um pedido por direção, então saída e entrada andam juntas.
- O padrão tem uma regra a mais: uma troca em andamento decide o que `d` faz. Se o dispositivo desejado já é o alvo, `d` não faz nada, e a linha de ações também esconde `d default`. Um dispositivo removido é tratado assim: o desejado que a lista perdeu é descartado, e vale o enviado. Se o enviado some e nada mais é desejado, a alteração termina.
- A confirmação do padrão é a marca `default` da lista no dispositivo enviado. Um sistema que mantém outro padrão termina pelo prazo de 1 segundo, e isso não é falha.
- O mudo tem outra regra: cada `m` inverte o estado desejado (`wanted`), e o comando envia sempre o estado final, nunca uma inversão. Um `m` depois de o comando terminar, mas antes da confirmação, envia o novo estado na hora. Volume e mudo do mesmo dispositivo têm mapas separados, então um não espera o outro.
- Cada dispositivo tem no máximo um comando por vez. Os toques seguintes acumulam pontos em `pending`, e o `target` é o volume esperado depois de todos. `fitDelta` aplica os limites sobre `target`, para que a ordem dos toques conte.
- Quando o comando termina, a alteração espera o sistema mostrar outro volume na lista, e não o valor exato, porque alguns aparelhos arredondam. Se a lista já tiver mudado, os pontos restantes seguem na hora. Senão, esperam `confirmWait` (1 segundo) e seguem assim mesmo. Os pontos são recalculados sobre o volume confirmado.
- A tela mostra só o volume da lista, nunca o esperado.
- Uma alteração some quando o dispositivo sai da lista, fica com volume desconhecido ou há `Updates paused` ou falha de atualização. Os pontos pendentes são descartados.
- Falha do comando mostra `Could not change volume: <causa>` na primeira linha, em Erro, com a causa limpa e cortada com `…`. Se `Updates paused` também valer, só ele aparece. A próxima tecla apaga o aviso.
- `volumeDoneMsg` e `volumeExpiredMsg` carregam o `seq` da alteração. Uma mensagem de um comando mais antigo é ignorada.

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
| `h`, `l` | Diminui ou aumenta o volume ou o ganho em 5 pontos | Com lista na tela, sem `Updates paused`, com volume conhecido e fora do aviso de tamanho |
| `m` | Silencia ou reativa | Com lista na tela, sem `Updates paused`, com mudo conhecido e fora do aviso de tamanho |
| `d` | Torna o dispositivo o padrão da sua direção | Com lista na tela, sem `Updates paused`, fora do aviso de tamanho, e quando o dispositivo ainda não é o padrão |
| `t` | Alterna o tema | Sempre, com cores |
| `i` | Alterna o idioma | Sempre |
| `q`, `Ctrl+C` | Sair | Sempre |

Não há teclas para o início ou o fim da lista.
