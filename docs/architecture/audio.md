# Camada de áudio

`internal/audio` descobre e controla dispositivos de áudio e isola o restante da aplicação dos detalhes do sistema.

## Responsabilidades

- Definir os tipos do domínio, como dispositivo e direção (entrada ou saída).
- Consultar e alterar o estado do áudio.
- Converter as respostas do sistema para os tipos do domínio.
- Classificar falhas em erros que a interface consiga explicar.

## Regras

- Exponha somente tipos do domínio. Comandos, JSON e nomes específicos do backend ficam em código não exportado.
- Separe a execução da consulta da interpretação da resposta, para testar a interpretação com dados fixos.
- Identifique dispositivos por um ID estável, nunca pelo nome exibido, que pode se repetir.
- Toda operação externa recebe `context.Context` e tem tempo limite.
- Trate toda resposta do sistema como não confiável: valide o formato e devolva erro se ela for inválida.
- Represente a ausência de um valor explicitamente, sem trocá-la por zero ou `false`.
- Mantenha um único backend no pacote. Só extraia uma abstração quando existir um segundo.

## Dispositivos

- Um dispositivo é um nó de áudio que o usuário escolhe: saída, entrada ou virtual. Monitores ficam de fora.
- Os nós que o Bluetooth cria para um fone (`bluez5.loopback` verdadeiro) ficam de fora. Isso inclui o microfone do fone, que é a única entrada pública dele: a consulta não o lista. Foi uma decisão do usuário na entrega 004/02, que contraria a RF-001 da 002. Outros fluxos de loopback não são afetados.

## Acompanhamento dos dispositivos

O PipeWire é o primeiro backend. `Watch` mantém um `pw-dump --monitor --no-colors` aberto, que envia o estado inicial e um lote a cada mudança. Cada lote passa por quatro etapas, cada uma em um arquivo:

1. `streamCommand` executa o processo e envia cada valor JSON como um lote. Um fluxo que termina é falha, mesmo com código 0. Cancelar o contexto encerra o processo, e o erro é o do contexto (`pipewire.go`).
2. `decodeBatch` exige um array. `objectState.apply` junta os objetos por `id` e diz se algo guardado mudou. Guarda só `Node`, `Device` e `Metadata`. Outro tipo, ou `info` nulo, remove o `id`, o que também cobre números reutilizados (`pipewire_state.go`).
3. `objectState.endpoints` interpreta os objetos por `id` crescente, e `decodeObjects` converte os nós de áudio em `endpoint` (`pipewire_decode.go`).
4. `finishDevices` aplica o nome com porta, quando o nome se repete, e a ordem. Não conhece o backend (`discovery.go`).

`watch` (`watch.go`) junta essas etapas em sessões. Cada abertura do processo é uma sessão, com estado vazio, e a sessão termina com a primeira falha. Depois, o processo é aberto de novo. O canal de `Update` só fecha depois que o processo terminou.

Tempos, todos em `watch.go`:

| Tempo | Valor | Regra |
| --- | --- | --- |
| Agrupamento | 100 ms | Conta da primeira mudança e não é renovado |
| Estado inválido | 1 s | Um estado que não pode ser interpretado espera a próxima mudança. Se durar mais, é falha |
| Primeira lista | 4 s | Sem nenhuma lista nesse prazo, é falha por tempo esgotado |
| Nova abertura | 2 s | Conta do fim da sessão que falhou |

Um lote que não é array é falha na hora, porque os lotes seguintes não seriam confiáveis. A lista só é enviada quando difere da última enviada na sessão. Depois de uma falha, a primeira lista da sessão seguinte é sempre enviada.

Um novo backend substitui o processo e a decodificação, e produz a mesma lista de `endpoint`.

## Alterações

`ChangeVolume` (`control.go`) soma pontos ao volume de um dispositivo, com `pactl`. Ela não limita o resultado: os limites ficam na interface, que sabe o volume mostrado.

- O ID do dispositivo é `direção:nome`, montado por `deviceID`. `parseDeviceID` separa só o primeiro dois-pontos, porque o nome técnico pode ter outros (`pipewire_decode.go`, `device.go`).
- `volumeArgs` monta `-- set-sink-volume <nome> +5%` ou `set-source-volume`. O `--` impede que um valor negativo seja lido como opção (`pactl.go`).
- `runControl` executa o comando com `LC_ALL=C`, porque o `pactl` traduz as mensagens e a interface mostra a causa como está. Um prazo de 2 segundos (`controlTimeout`) limita a espera, e cancelar o contexto encerra o processo.
- Código de saída diferente de zero vira `ErrRefused`, com a causa do stderr. Ferramenta ausente continua `ErrToolNotFound`, e prazo vencido vira `ErrTimeout`.
- `commandError` recebe o erro que classifica a falha, então a leitura usa `ErrServiceUnavailable` e a alteração, `ErrRefused`.
- `SetMuted` pede o estado final, `1` ou `0`, e não uma inversão. Assim, uma mudança feita por outro programa no mesmo instante não é desfeita por engano. Ela não mexe no volume.
- `SetDefault` usa `set-default-sink` ou `set-default-source`. O pedido grava a preferência do sistema, e não só do Knob, então a escolha vale depois que o Knob fecha. Um nome que não existe é recusado e vira falha.

## Idioma da ordenação

`Watch` recebe o idioma como `language.Tag`. O valor zero significa português do Brasil. A ordem dos nomes segue as regras do idioma, via `golang.org/x/text/collate`, ignorando apenas a caixa. Acentos continuam valendo, porque um `Ö` sueco fica depois de `Z`. Quem consulta é quem escolhe o idioma: a camada de áudio não guarda nenhuma configuração.
