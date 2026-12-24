# Spec: layout e tema

## Contexto

A tela atual mostra só o nome e o atalho de saída, sem estrutura nem tema. A listagem de dispositivos (subentrega 02) e a atualização ao vivo (03) precisam de um lugar definido para cada informação e de cores com significado fixo.

## Objetivo

Ter a estrutura da tela e o tema do Knob prontos, para que as próximas subentregas só preencham o conteúdo.

## Layout

```text
 Knob

                    [Outputs]   Inputs

                    Outputs will be listed here



 tab switch · t theme · q quit
```

- **RF-001:** a tela tem quatro regiões, de cima para baixo: nome na primeira linha, abas na terceira, conteúdo a partir da quinta e rodapé na última. Uma linha vazia separa cada região da seguinte.
- **RF-002:** o nome `Knob` fica sozinho na sua linha. As abas são `Outputs` e `Inputs`, nessa ordem. O rodapé mostra só atalhos que funcionam: `tab switch · t theme · q quit`.
- **RF-003:** o nome e o rodapé ficam alinhados à esquerda do terminal. As abas e o conteúdo formam um bloco de até 72 colunas, centralizado na horizontal, com os textos alinhados à esquerda dentro dele. Tudo mantém uma coluna de margem de cada lado. Em terminais mais estreitos, o bloco ocupa a largura disponível entre as margens.
- **RF-004:** o layout se ajusta quando o terminal é redimensionado. Nenhuma linha passa da largura do terminal, e a tela não passa da altura.
- **RF-005:** o tamanho mínimo é de 60 colunas por 15 linhas. Abaixo dele, em qualquer das duas medidas, a tela inteira dá lugar a um aviso centralizado que pede o redimensionamento:

```text
     Terminal too small
  Resize to at least 60×15
    Current size: 48×12

      t theme · q quit
```

- **RF-006:** o tamanho atual no aviso acompanha o redimensionamento. Se nem o aviso couber, as linhas são cortadas na largura e as últimas saem primeiro. Ao atingir o mínimo, a tela volta sozinha, com a mesma aba e o tema em uso no aviso.

## Abas

- **RF-007:** o Knob abre em `Outputs`. `Tab` alterna entre as duas abas.
- **RF-008:** a aba ativa aparece entre colchetes e em destaque, para ser reconhecida também sem cor.
- **RF-009:** até a subentrega 02, cada aba mostra um texto provisório: `Outputs will be listed here` ou `Inputs will be listed here`.
- **RF-010:** `q`, `Ctrl+C` e `t` funcionam em qualquer aba e em qualquer tamanho, inclusive com o aviso na tela. `Tab` não faz nada durante o aviso, porque as abas não estão visíveis.

## Teclas

- **RF-011:** o Knob segue o mapa abaixo. Nesta subentrega, só funcionam as teclas marcadas com 01. As demais não fazem nada e não aparecem no rodapé.

| Tecla | Ação | Quando |
| --- | --- | --- |
| `Tab` | Alternar a aba | 01 |
| `t` | Alternar o tema | 01 |
| `q`, `Ctrl+C` | Sair | 01 |
| `j` / `k` | Mover a seleção para baixo / para cima | 02 |
| `h` / `l` | Diminuir / aumentar o volume ou o ganho | Outra entrega |

## Tema

- **RF-012:** o Knob tem paleta própria, com uma versão para fundo escuro e outra para fundo claro:

| Papel | Uso | Escuro | Claro |
| --- | --- | --- | --- |
| Fundo | Toda a tela | `#1B1A20` | `#FAF9FB` |
| Texto | Conteúdo principal | `#ECEAF0` | `#26242C` |
| Destaque | Nome e aba ativa | `#FF79B0` | `#B0245F` |
| Secundário | Aba inativa, atalhos e textos de apoio | `#A0A0AB` | `#5C5C66` |
| Nível | Barra de volume (a partir da 02) | `#5FD7A0` | `#0B6B45` |
| Erro | Falhas (a partir da 02) | `#FF8080` | `#B3261E` |

- **RF-013:** o Knob aplica o fundo e o texto da versão em uso à tela inteira e devolve as cores do terminal ao sair.
- **RF-014:** ao abrir, a versão segue o fundo informado pelo terminal. Sem essa informação, vale a escura. A tela não espera a resposta para aparecer.
- **RF-015:** `t` alterna entre a versão escura e a clara, em qualquer aba e no aviso de tamanho. A escolha vale até fechar o programa e prevalece sobre uma resposta do terminal que chegue depois.
- **RF-016:** em terminais com menos cores, os tons são aproximados. Com `NO_COLOR`, o Knob não aplica cor nenhuma, nem o fundo, e a tela continua compreensível. Nesse caso, `t` não faz nada e sai do rodapé e do aviso.
- **RF-017:** cada cor de texto tem contraste de pelo menos 4,5:1 com o fundo da própria versão.

Nível e Erro só entram no código quando forem usados.

## Decisões

- **Abas**, em vez de dois painéis empilhados ou seções sem borda: sobra espaço por dispositivo, inclusive para uma barra de volume. Em troca, uma mudança na aba oculta não é vista. A subentrega 03 deve tratar esse caso.
- **Paleta própria**, em vez das cores do terminal: dá a mesma identidade em qualquer máquina. Em troca, exige duas versões e a detecção do fundo.
- **Fundo pintado pelo Knob**, em vez do fundo do terminal: garante a leitura nas duas versões ao usar `t`. Em troca, esconde a transparência do terminal.
- **Mínimo de 60×15**, em vez de uma versão compacta para telas menores: há um só layout para manter. Em troca, o Knob não funciona em painéis muito estreitos.
- **Bloco central de até 72 colunas**, em vez da largura total: mantém nome e volume próximos em telas largas.

## Fora de escopo

- Dispositivos reais, contagem nas abas, seleção com `j`/`k` e rolagem (02).
- Atualização ao vivo (03).
- Alterar volume ou ganho com `h`/`l`, mudo ou dispositivo padrão. Ficam para outras entregas.
- Outros temas de cor, lembrar o tema escolhido, arquivo de configuração e tradução da interface.
- Uso do mouse.

## Critérios de aceite

- **CA-001:** testes em 80×24, 120×40 e 60×15 confirmam nome, abas e rodapé nas posições definidas, o nome e o rodapé à esquerda, o bloco central centralizado com até 72 colunas e nenhuma linha além da largura ou da altura. (RF-001 a RF-004)
- **CA-002:** testes em 59×15 e 60×14 mostram só o aviso, com o mínimo e o tamanho atual. `q` e `Ctrl+C` encerram, `t` troca o tema do aviso e `Tab` não tem efeito. Um teste em 10×2 confirma que nada passa da tela. Ao voltar para 60×15, a aba é a mesma e o tema é o escolhido no aviso. (RF-005, RF-006 e RF-010)
- **CA-003:** testes confirmam que o Knob abre em `Outputs`, que `Tab` vai e volta e que os colchetes e o texto provisório acompanham a aba. Confirmam também que `h`, `j`, `k` e `l` não mudam nada. (RF-007 a RF-009 e RF-011)
- **CA-004:** testes confirmam a versão escura sem resposta do terminal, a clara com fundo claro e a escura com fundo escuro. Confirmam também que `t` vai e volta e que a escolha resiste a uma resposta tardia do terminal. (RF-012 a RF-015)
- **CA-005:** um teste calcula o contraste das cores em uso e exige pelo menos 4,5:1. (RF-017)
- **CA-006:** um teste confirma que, sem suporte a cores, nenhuma cor é aplicada, `t` não tem efeito, o rodapé mostra `tab switch · q quit` e o aviso mostra `q quit`. (RF-016)
- **CA-007:** em um terminal real, a tela é conferida nas duas versões, com `t`, com `NO_COLOR=1` e ao redimensionar. Ao sair, as cores do terminal voltam ao normal. (RF-004 e RF-013 a RF-016)
- **CA-008:** `make check` passa sem acessar o áudio da máquina.
