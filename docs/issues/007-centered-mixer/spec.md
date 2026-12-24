# Spec: mixer centralizado

## Contexto

As abas e o conteúdo já formam um bloco centralizado na horizontal, mas sempre começam na terceira linha. Em um terminal alto, com poucos dispositivos, o mixer fica preso no topo e o resto da tela fica vazio.

## Objetivo

Mostrar as abas e o conteúdo no centro do terminal, na horizontal e na vertical, sem que o bloco mude de lugar ao trocar de aba.

## Layout

Exemplo com duas saídas e uma entrada:

```text
 Knob



                    [Outputs 2]   Inputs 1

                    ❯ Headphones            default
                      ██████████░░░░░░░░░░    50%

                      Speakers
                      ██████░░░░░░░░░░░░░░    30%



 h/l volume · m mute
 j/k move · tab switch · t theme · i idiom · q quit
```

## Requisitos

- **RF-001:** o bloco central é formado pelas abas, uma linha vazia e o conteúdo. Ele fica centralizado na altura total do terminal. Quando as linhas livres são ímpares, a linha a mais fica embaixo.
- **RF-002:** na horizontal, nada muda: o bloco continua centralizado, com até 72 colunas, uma coluna de margem de cada lado e os textos alinhados à esquerda dentro dele.
- **RF-003:** o nome e os avisos continuam na primeira linha, as ações na penúltima e o rodapé na última, na margem esquerda. Há sempre pelo menos uma linha vazia entre eles e o bloco.
- **RF-004:** com a lista na tela, a altura do bloco é a da aba que ocupa mais linhas. `Tab`, `j` e `k` não movem o bloco. Na aba menor, a sobra fica vazia embaixo da lista.
- **RF-005:** no carregamento e na falha, o bloco é centralizado pela altura do texto mostrado.
- **RF-006:** o bloco é recalculado quando o terminal muda de tamanho e quando a chegada ou a saída de um dispositivo muda a altura da maior aba.
- **RF-007:** a quantidade de linhas para o conteúdo não muda. Quando a lista ocupa todas elas, o bloco começa na terceira linha, como hoje, e a rolagem funciona do mesmo jeito.

## Abordagens

- **Centralizar só as abas e o conteúdo (escolhida pelo usuário):** o nome e as teclas têm lugar fixo. Em troca, em terminais altos as teclas ficam longe da lista.
- **Centralizar a tela inteira como um painel:** deixa as teclas perto da lista. Em troca, os avisos e o rodapé mudam de linha com o número de dispositivos.
- **Altura da maior aba (escolhida pelo usuário):** o bloco não pula com `Tab`. Em troca, a aba menor parece um pouco acima do centro.
- **Altura da aba ativa:** o centro é exato em cada aba. Em troca, as abas mudam de linha a cada `Tab`.

## Fora de escopo

- Mudar a largura do bloco, o tamanho mínimo, as cores, os textos ou as teclas.
- Centralizar os textos dentro do bloco.
- Mudar o aviso de terminal pequeno, que já é centralizado.

## Critérios de aceite

- **CA-001:** com duas saídas e uma entrada, as abas ficam na linha 9 em 80×24 e na linha 17 em 120×40. A coluna inicial do bloco é a mesma de hoje. (RF-001 e RF-002)
- **CA-002:** em 60×15, 80×24 e 120×40, o nome fica na primeira linha, as ações na penúltima e o rodapé na última, com uma linha vazia ou mais entre eles e o bloco. (RF-003)
- **CA-003:** com quantidades diferentes de dispositivos nas abas, inclusive uma aba vazia, as abas ficam na mesma linha antes e depois de `Tab`. O mesmo vale para `j` e `k`, inclusive com rolagem. (RF-004)
- **CA-004:** em 80×24, as abas ficam na linha 11 no carregamento e na linha 10 em uma falha sem orientação e com causa de uma linha. (RF-005)
- **CA-005:** as abas mudam para a linha esperada ao redimensionar e quando a maior aba ganha ou perde um dispositivo. (RF-006)
- **CA-006:** em 60×15, com três ou mais dispositivos em uma aba, as abas ficam na linha 3 e a lista mostra os mesmos dispositivos e a mesma contagem de ocultos que hoje. (RF-007)
- **CA-007:** a tela é conferida em um terminal real, em tamanhos diferentes, sem alterar o áudio.
- **CA-008:** `make check` passa sem acessar o áudio da máquina.
