# Spec: listagem de dispositivos

## Contexto

A camada de áudio já descobre os dispositivos (entregas 002 e 003), e a subentrega 01 definiu a tela e o tema. As abas ainda mostram um texto provisório.

## Objetivo

Mostrar os dispositivos de entrada e saída com nome, volume, mudo e padrão, e permitir percorrê-los pelo teclado.

## Lista

```text
 Knob

    [Outputs 3]   Inputs 3

    ❯ soundcore Space Q45                                    default
      ██████████████████████████████████████████░░░░░░          87%

      HDA NVidia                                               muted
      ███████████████████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░          40%

    ↓ 1 more

 j/k move · tab switch · t theme · q quit
```

- **RF-001:** cada aba lista os dispositivos do seu tipo, na ordem devolvida pela camada de áudio.
- **RF-002:** cada dispositivo ocupa duas linhas, com uma linha vazia entre um e outro. A primeira traz o nome à esquerda e o estado à direita. A segunda traz a barra e a porcentagem.
- **RF-003:** o estado mostra `default` no dispositivo padrão e `muted` no silenciado. Com os dois, `default · muted`. Sem nenhum, fica vazio.
- **RF-004:** a barra só fica vazia em 0% e só fica cheia a partir de 100%. Acima de 100%, ela continua cheia, e a porcentagem mostra o valor real.
- **RF-005:** um valor desconhecido aparece como desconhecido: `unknown` no lugar da barra e da porcentagem, `mute unknown` ou `default unknown` no estado.
- **RF-006:** um nome que não cabe é cortado com `…`, sem empurrar o estado. Sequências de controle são removidas dos nomes.
- **RF-007:** as abas mostram a quantidade de dispositivos, como `[Outputs 3]`. Antes da primeira lista e em caso de falha, aparecem sem número.

## Seleção e rolagem

- **RF-008:** `❯` e o destaque marcam o dispositivo selecionado. Ao receber a lista, cada aba seleciona o seu dispositivo padrão ou, sem um padrão, o primeiro.
- **RF-009:** `j` desce e `k` sobe um dispositivo, parando nas pontas. Cada aba guarda a sua seleção, inclusive ao trocar de aba, redimensionar ou passar pelo aviso de tamanho.
- **RF-010:** quando a lista não cabe, ela rola para manter o selecionado visível e mostra só dispositivos inteiros. Uma linha abaixo indica quantos estão ocultos: `↑ 1 more`, `↓ 2 more` ou `↑ 1 more · ↓ 2 more`.
- **RF-011:** `j/k move` aparece no rodapé, antes dos demais atalhos, só quando a aba tem mais de um dispositivo. Durante o aviso de tamanho, `j` e `k` não fazem nada.

## Outros estados

- **RF-012:** a consulta começa ao abrir e não trava a tela. Até ela terminar, o conteúdo mostra `Loading devices…`. Trocar de aba, trocar o tema e sair continuam funcionando.
- **RF-013:** uma aba sem dispositivos mostra `No output devices` ou `No input devices`.
- **RF-014:** uma falha mostra `Could not read audio devices`, a orientação abaixo e a causa original. A causa ocupa até 3 linhas; título e orientação ficam acima dela, num total de até 6 linhas. O Knob continua aberto.

| Falha | Orientação |
| --- | --- |
| Ferramenta não instalada | `Install the missing audio tool.` |
| Serviço indisponível | `Check that the audio service is running.` |
| Tempo esgotado | `The audio service did not respond in time.` |
| Resposta inválida | `The audio service sent an unexpected response.` |
| Outra | Só a causa |

## Cores

- **RF-015:** até 100%, a barra usa a cor Nível. Acima de 100%, ela passa em gradiente de Nível, à esquerda, para Erro, à direita, para alertar sobre o volume alto. No dispositivo mudo, ela usa Secundário, qualquer que seja o volume.
- **RF-016:** o nome selecionado usa Destaque, os demais usam Texto, e o estado usa Secundário. O título da falha usa Erro. Todas vêm da paleta da subentrega 01, e a tela continua compreensível sem cores: acima de 100%, a porcentagem informa o excesso.

## Fora de escopo

- Atualização da lista depois de aberta e recuperação de falhas (03).
- Alterar volume, ganho, mudo ou dispositivo padrão.
- Busca, filtros, mouse e teclas para ir ao início ou ao fim.

## Critérios de aceite

- **CA-001:** testes com dispositivos falsos confirmam a separação por aba, a ordem, a contagem e as duas linhas de cada dispositivo. (RF-001, RF-002 e RF-007)
- **CA-002:** testes cobrem cada combinação de `default` e `muted`, os volumes 0, 1, 40, 99, 100 e 108 e cada valor desconhecido. (RF-003 a RF-005)
- **CA-003:** testes cobrem nome longo, com caracteres de largura dupla e com sequência de controle, sem passar da largura em 60×15 e em 120×40. (RF-006)
- **CA-004:** testes confirmam a seleção inicial, o movimento, as pontas e a seleção guardada por aba, após resize e após o aviso. (RF-008, RF-009 e RF-011)
- **CA-005:** testes com 8 dispositivos em 60×15 confirmam que o selecionado está sempre visível, sem dispositivo pela metade, com a indicação correta no início, no meio e no fim. (RF-010)
- **CA-006:** testes confirmam carregando, aba vazia e cada falha, com troca de aba, tema e saída funcionando. (RF-012 a RF-014)
- **CA-007:** o teste de contraste passa a incluir Nível, Erro e todos os tons do gradiente, com pelo menos 4,5:1. Outro teste confirma as cores da barra em 100%, em 101% e no dispositivo mudo acima de 100%, e a ausência de cor sem suporte. (RF-015 e RF-016)
- **CA-008:** em um terminal real, a lista bate com o que o sistema informa, em consulta somente de leitura, nos dois temas e com `NO_COLOR=1`.
- **CA-009:** `make check` passa sem acessar o áudio da máquina.
