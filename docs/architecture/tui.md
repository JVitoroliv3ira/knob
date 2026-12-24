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

## Teclas

| Tecla | Ação | Quando |
| --- | --- | --- |
| `Tab` | Alterna a aba | Fora do aviso |
| `t` | Alterna o tema | Sempre, com cores |
| `q`, `Ctrl+C` | Sair | Sempre |

`j`/`k` e `h`/`l` ficam para as subentregas 02 e seguintes.
