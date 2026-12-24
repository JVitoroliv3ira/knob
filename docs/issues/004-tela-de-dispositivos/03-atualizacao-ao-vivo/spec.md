# Spec: atualização ao vivo

## Contexto

Com a subentrega 02, o Knob mostra os dispositivos como estavam ao abrir. Se o volume muda em outro programa ou um fone é conectado, a tela fica desatualizada, contra o princípio de que o sistema é a fonte da verdade.

## Objetivo

Manter a tela igual ao estado do sistema enquanto o Knob está aberto, e se recuperar sozinho quando a comunicação com o áudio cair.

## Atualização

- **RF-001:** a tela reflete em até 1 segundo, sem ação do usuário, as mudanças de volume, mudo, dispositivo padrão, nome e porta em uso, e os dispositivos conectados ou removidos.
- **RF-002:** o Knob é avisado das mudanças pelo sistema, sem consultas periódicas. Sem mudanças, ele não faz consultas nem redesenha a tela.
- **RF-003:** em uma sequência rápida de mudanças, estados intermediários podem ser pulados, mas o último sempre aparece.
- **RF-004:** um estado passageiro durante a conexão ou a remoção de um aparelho não aparece como falha.
- **RF-005:** a contagem das duas abas acompanha as mudanças. As demais mudanças da aba oculta aparecem ao abri-la.
- **RF-006:** as mudanças continuam valendo durante o aviso de tamanho e aparecem quando a tela volta.

## Seleção

- **RF-007:** a seleção acompanha o dispositivo, não a posição. Ela não muda quando a ordem ou o padrão muda.
- **RF-008:** se o dispositivo selecionado for removido, a seleção passa para o que ocupou a posição dele ou, se era o último, para o novo último. Quando uma aba vazia recebe dispositivos, vale a seleção inicial da subentrega 02.

## Falhas

- **RF-009:** se a comunicação cair com uma lista na tela, a lista continua, com a seleção e as teclas funcionando. Ao lado do nome aparece `Updates paused · reconnecting…`, na cor Erro.
- **RF-010:** depois de qualquer falha, inclusive ao abrir, o Knob tenta de novo a cada 2 segundos. Ao conseguir, a lista atual substitui a tela de falha ou a lista antiga, e o aviso some.
- **RF-011:** entre as tentativas, a tela não volta para `Loading devices…`. Se a causa da falha mudar, a tela de falha mostra a nova.
- **RF-012:** se a primeira lista não chegar em 5 segundos, vale a falha de tempo esgotado. Depois dela, ficar sem avisos é normal e não é falha.
- **RF-013:** uma mudança em formato inválido conta como falha de comunicação. O Knob nunca mostra uma lista parcial.

## Encerramento

- **RF-014:** ao sair com `q` ou `Ctrl+C`, ou por falha da interface, nenhum processo iniciado pelo Knob continua rodando.
- **RF-015:** acompanhar as mudanças não altera o áudio. A interface continua sem conhecer ferramentas ou formatos do sistema.

## Decisões

- **Processo aberto que avisa das mudanças**, em vez de consultar a cada segundo: a tela reage quase na hora e não há trabalho com o sistema parado. Em troca, o Knob precisa juntar as mudanças ao estado e reabrir o processo se ele cair.
- **Só a contagem indica mudanças na aba oculta**, em vez de um marcador: há menos estado para manter. Em troca, uma mudança de volume ou de padrão ali só é vista ao abrir a aba.

## Fora de escopo

- Alterar volume, ganho, mudo ou dispositivo padrão.
- Notificações, histórico de mudanças e destaque do que mudou.
- Tecla para recarregar e configuração do intervalo de tentativa.

## Critérios de aceite

- **CA-001:** testes com respostas fixas confirmam mudança de volume, mudo, padrão e porta, e dispositivo conectado e removido, inclusive quando o sistema reutiliza o número de um removido. (RF-001)
- **CA-002:** testes confirmam que uma sequência rápida termina no último estado e que um estado passageiro inválido, seguido de um válido, não gera falha. (RF-003 e RF-004)
- **CA-003:** testes confirmam a contagem da aba oculta e as mudanças recebidas durante o aviso de tamanho. (RF-005 e RF-006)
- **CA-004:** testes confirmam a seleção após mudança de ordem, remoção no meio e no fim, aba que fica vazia e aba que volta a ter dispositivos. (RF-007 e RF-008)
- **CA-005:** testes com tempo simulado cobrem queda com lista na tela, falha ao abrir, novas tentativas a cada 2 segundos, mudança de causa, recuperação, tempo esgotado na primeira lista e silêncio longo sem falha. (RF-009 a RF-013)
- **CA-006:** um teste com um processo falso confirma que ele termina quando o acompanhamento é cancelado. Em um terminal real, nenhum processo sobra após `q` e `Ctrl+C`. (RF-014)
- **CA-007:** em um terminal real, o usuário muda volume, mudo e padrão em outro programa e conecta e remove um aparelho. A tela acompanha em até 1 segundo. (RF-001)
- **CA-008:** em um terminal real, com autorização prévia do usuário, o serviço de áudio é reiniciado. O aviso aparece, e a tela se recupera sozinha. (RF-009 e RF-010)
- **CA-009:** com o sistema parado por 1 minuto, o Knob não inicia processos novos. (RF-002)
- **CA-010:** `make check` passa sem acessar o áudio da máquina, e nada exportado por `internal/audio` cita o backend. (RF-015)
