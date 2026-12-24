# Spec: descoberta de dispositivos de áudio

## Contexto

O Knob ainda não acessa o áudio. Listar dispositivos, ajustar volume, silenciar e trocar o padrão dependem de saber quais dispositivos existem e em que estado estão.

A implementação anterior mostrava nomes como `alsa_output.pci-0000_00_1f.3.analog-stereo`. Ela lia o `pactl` em JSON, que troca textos com acento por `(null)`, e usava o identificador técnico no lugar do nome perdido.

## Objetivo

A camada de áudio devolve, em uma consulta, todos os dispositivos de entrada e saída, com nome legível e estado atual.

## Requisitos

### Dispositivos

- **RF-001:** a consulta devolve os dispositivos de entrada e de saída que os aplicativos podem usar, inclusive os virtuais. Monitores, que são entradas que capturam o som de uma saída, ficam de fora. Exceção desde a entrega 004/02: os nós de loopback do Bluetooth (`bluez5.loopback`), incluindo o microfone do fone, ficam de fora (ver [camada de áudio](../../architecture/audio.md#dispositivos)).
- **RF-002:** cada dispositivo tem os dados abaixo.

| Dado | Conteúdo |
| --- | --- |
| ID | Identificador estável entre consultas e único na lista |
| Nome | Texto legível, conforme RF-004 a RF-006 |
| Tipo | Entrada ou saída |
| Volume | Volume da saída ou ganho da entrada, em porcentagem |
| Padrão | Se é o dispositivo padrão do seu tipo |
| Mudo | Se está silenciado |

- **RF-003:** a lista traz primeiro as saídas e depois as entradas, cada grupo ordenado por nome e, em caso de empate, por ID.

### Nome

- **RF-004:** o nome é o do aparelho, sem perfil técnico: `Áudio interno`, e não `Áudio interno Estéreo analógico`.
- **RF-005:** se dois dispositivos do mesmo tipo tiverem o mesmo nome, cada um recebe a porta em uso, quando conhecida: `Áudio interno · Alto-falantes`. Se ainda assim forem iguais, os nomes se repetem e o ID os diferencia.
- **RF-006:** sem o nome do aparelho, usa-se a descrição do dispositivo e, na falta dela, o identificador técnico. O nome nunca é vazio nem `(null)`.
- **RF-007:** acentos são preservados, qualquer que seja o idioma do terminal.

### Estado

- **RF-008:** o volume usa a mesma escala do sistema, arredondado para um inteiro, e pode passar de 100%. Com canais diferentes, vale o mais alto.
- **RF-009:** o volume de um dispositivo mudo continua sendo informado.
- **RF-010:** há no máximo um padrão por tipo. Se o padrão do sistema não estiver na lista, nenhum dispositivo daquele tipo é marcado.
- **RF-011:** volume, mudo ou padrão que não puderem ser lidos são informados como desconhecidos, nunca como `0` ou `false`, e não impedem a consulta.

### Consulta e falhas

- **RF-012:** a consulta não altera o áudio, pode ser cancelada e termina em até 5 segundos.
- **RF-013:** um sistema sem dispositivos devolve uma lista vazia, sem erro.
- **RF-014:** estas falhas são distinguíveis entre si: ferramenta de áudio não instalada, serviço de áudio indisponível, tempo esgotado e resposta inválida.
- **RF-015:** em caso de falha, a consulta não devolve uma lista parcial. Dispositivo sem identificador ou com ID repetido torna a resposta inválida.

### Backend

- **RF-016:** o primeiro backend é o PipeWire, no Linux. Os dados e as falhas devolvidos não expõem nada específico dele, para que outro backend possa ser incluído sem mudar quem usa a camada de áudio. O ID é opaco: quem o recebe não interpreta seu conteúdo. O texto de um erro pode citar a ferramenta ou a causa original, para o usuário saber o que corrigir. O código diferencia as falhas pelo tipo do erro, nunca pelo texto.

## Fora de escopo

- Mostrar os dispositivos na tela.
- Alterar volume, mudo ou dispositivo padrão.
- Acompanhar mudanças em tempo real.
- Informar se há algo conectado à porta, como um monitor HDMI.
- Volume por canal, aplicativos que estão tocando e apelidos definidos pelo usuário.
- Outros backends e a escolha entre eles.

## Critérios de aceite

- **CA-001:** com respostas fixas contendo saídas, entradas, um dispositivo virtual e um monitor, a lista traz todos menos o monitor, com os seis dados corretos e na ordem definida. (RF-001 a RF-003)
- **CA-002:** testes cobrem nome com acento, nome repetido com e sem porta e cada alternativa para nome ausente. (RF-004 a RF-007)
- **CA-003:** testes cobrem volume acima de 100%, canais diferentes, dispositivo mudo e padrão ausente da lista. (RF-008 a RF-010)
- **CA-004:** testes cobrem volume, mudo e padrão desconhecidos, sem confundi-los com `0` ou `false`. (RF-011)
- **CA-005:** testes cobrem lista vazia, cancelamento e cada falha, sem lista parcial. (RF-012 a RF-015)
- **CA-006:** em uma máquina real, uma consulta manual somente de leitura traz os mesmos dispositivos, volumes, mudos e padrões que o sistema informa, com nomes legíveis e acentuados.
- **CA-007:** `make check` passa sem acessar o áudio da máquina.
- **CA-008:** nenhum tipo, função ou erro exportado por `internal/audio` cita o PipeWire, suas ferramentas ou seus formatos. (RF-016)
