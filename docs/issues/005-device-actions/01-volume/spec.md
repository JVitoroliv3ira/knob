# Spec: volume e ganho

## Contexto

O Knob lista os dispositivos e acompanha o sistema ao vivo, mas não altera nada. Para mudar um volume, o usuário ainda precisa de outro programa.

A entrega 005 traz as ações sobre o dispositivo selecionado, em três subentregas:

1. **01-volume:** aumentar e diminuir o volume ou o ganho. É esta spec.
2. **02-mute:** silenciar e reativar, com `m`.
3. **03-default:** definir o dispositivo padrão, com `d`.

## Objetivo

Aumentar e diminuir, pelo teclado, o volume da saída ou o ganho da entrada selecionada, vendo na tela o valor confirmado pelo sistema.

## Volume

- **RF-001:** `l` aumenta e `h` diminui em 5 pontos percentuais o volume do dispositivo selecionado. Na aba `Inputs`, as teclas mudam o ganho.
- **RF-002:** partindo do volume confirmado pelo sistema, o Knob nunca pede um valor abaixo de 0% nem acima de 150%. Perto de um limite, o passo é menor: de 148% vai a 150%, e de 3% vai a 0%.
- **RF-003:** um volume acima de 150%, definido em outro programa, pode ser diminuído, mas não aumentado.
- **RF-004:** a tela mostra somente o volume confirmado pelo sistema, em até 1 segundo depois da alteração.
- **RF-005:** com a tecla segurada, todos os toques contam, respeitando os limites. A tela pode pular valores intermediários.
- **RF-006:** uma alteração vale para o dispositivo que estava selecionado no momento do toque, mesmo que a seleção ou a aba mude em seguida. Se ele for removido, os toques ainda não aplicados são descartados.
- **RF-007:** o balanço entre canais é preservado, exceto quando um canal chega a 0%.
- **RF-008:** mudar o volume não altera o mudo nem o dispositivo padrão. Um dispositivo mudo continua mudo.
- **RF-009:** `h` e `l` não fazem nada durante o carregamento, na tela de falha, com `Updates paused`, em uma aba vazia, com o aviso de tamanho ou quando o volume é desconhecido.

## Rodapé

- **RF-010:** o rodapé passa a ter duas linhas, as últimas da tela. A de cima mostra as ações, e a de baixo, a navegação.
- **RF-011:** a linha de ações mostra `h/l volume` em `Outputs` e `h/l gain` em `Inputs`, somente quando as teclas funcionam. Nos outros casos, ela fica vazia, e a navegação não muda de lugar.
- **RF-012:** o aviso de tamanho mostra somente a linha de navegação. O tamanho mínimo continua 60×15, e nele uma lista de 3 dispositivos ainda aparece inteira.

```text
 Knob

      [Outputs 3]   Inputs 2

      ❯ Áudio interno                                       default
        ████████████████████░░░░░░░                             76%

 h/l volume
 j/k move · tab switch · t theme · q quit
```

Ao fim da entrega 005, a linha de ações será `h/l volume · m mute · d default`. Cada tecla só aparece na subentrega em que passa a funcionar.

## Falhas

- **RF-013:** se a alteração falhar, a primeira linha mostra `Could not change volume` e a causa, na cor Erro. A lista e as teclas continuam funcionando, e os toques ainda não aplicados são descartados.
- **RF-014:** o aviso de falha some na próxima tecla. Se `Updates paused` também valer, só ele aparece.
- **RF-015:** uma alteração que não termina em 2 segundos é falha de tempo esgotado.
- **RF-016:** sem a ferramenta que altera o áudio, a lista continua funcionando, e só a alteração falha, com o nome da ferramenta na causa.

```text
 Knob  Could not change volume: audio tool not found: pactl
```

## Encerramento

- **RF-017:** ao sair, a alteração em andamento termina ou expira, e nenhum processo iniciado pelo Knob continua rodando. Os toques ainda não aplicados são descartados.
- **RF-018:** a interface continua sem conhecer ferramentas ou formatos do sistema.

## Decisões

- **`pactl` para alterar o áudio:** o `pw-dump`, usado hoje, só lê. O `pactl` encontra o dispositivo pelo nome estável, preserva o balanço e informa a falha pelo código de saída. Em troca, o Knob passa a exigir o `pactl` e o `pipewire-pulse` para as ações.
  - **`wpctl`**, descartado: usa um número que o PipeWire reutiliza, com risco de agir no dispositivo errado, e iguala os canais.
  - **`pw-cli`**, descartado: não traz requisito novo, mas esconde certas falhas com código 0 e exigiria tratar as portas de hardware.
- **Limite de 150%**, em vez de 100%: permite amplificar um som baixo. Em troca, segurar a tecla passa de 100% sem parar. A barra já mostra o excesso.
- **Ações desligadas com `Updates paused`:** o volume na tela pode estar velho, e o limite depende dele.
- **Rodapé em duas linhas**, em vez de uma: com `m` e `d`, uma linha teria 74 colunas, e o tamanho mínimo oferece 59. Em troca, o conteúdo perde uma linha. No tamanho mínimo, uma lista com mais de 3 dispositivos mostra 2 por vez, em vez de 3. Esta decisão substitui o rodapé de uma linha da entrega 004.

## Fora de escopo

- Silenciar, reativar e definir o dispositivo padrão.
- Setas, mouse e digitação de um valor.
- Passo e limite configuráveis.
- Ajuste de balanço ou por canal.
- Impedir que outro programa, mudando o volume no mesmo instante, leve a soma acima de 150%.

## Critérios de aceite

- **CA-001:** testes confirmam o passo de 5 pontos nas duas abas e o resultado a partir de 0%, 3%, 76%, 148%, 150% e 160%, nos dois sentidos. (RF-001 a RF-003)
- **CA-002:** testes confirmam que a tela só muda com o valor vindo do sistema e que vários toques seguidos somam o total esperado, sem passar dos limites. (RF-004 e RF-005)
- **CA-003:** testes confirmam a troca de seleção, a troca de aba e a remoção do dispositivo durante uma alteração. (RF-006)
- **CA-004:** testes confirmam cada situação em que as teclas não fazem nada e a linha de ações correspondente. (RF-009 e RF-011)
- **CA-005:** testes confirmam a posição das duas linhas do rodapé, o aviso de tamanho e a lista de 3 dispositivos em 60×15. (RF-010 e RF-012)
- **CA-006:** testes confirmam as falhas por ferramenta ausente, dispositivo removido e tempo esgotado, o descarte dos toques, a prioridade de `Updates paused` e o sumiço do aviso na próxima tecla. (RF-013 a RF-016)
- **CA-007:** um teste com um processo falso confirma que sair durante uma alteração não deixa processo rodando. (RF-017)
- **CA-008:** em um terminal real, com autorização prévia do usuário, o volume de uma saída e o ganho de uma entrada mudam com toques e com a tecla segurada. O balanço, o mudo e o padrão são mantidos, e o estado inicial é restaurado. (RF-001 e RF-005 a RF-008)
- **CA-009:** `make check` passa sem acessar o áudio da máquina, e nada exportado por `internal/audio` cita o backend. (RF-018)
