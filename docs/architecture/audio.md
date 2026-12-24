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

## Consulta de dispositivos

O PipeWire é o primeiro backend. A consulta de `ListDevices` tem três etapas, cada uma em um arquivo:

1. `runCommand` executa `pw-dump --no-colors`, com tempo limite e classificação das falhas (`pipewire.go`).
2. `decodeDump` converte a resposta em `endpoint`, sem executar nada (`pipewire_decode.go`).
3. `finishDevices` aplica o nome com porta, quando o nome se repete, e a ordem. Não conhece o backend (`discovery.go`).

Um novo backend substitui as etapas 1 e 2 e produz a mesma lista de `endpoint`.

## Idioma da ordenação

`ListDevices` recebe o idioma como `language.Tag`. O valor zero significa português do Brasil. A ordem dos nomes segue as regras do idioma, via `golang.org/x/text/collate`, ignorando apenas a caixa. Acentos continuam valendo, porque um `Ö` sueco fica depois de `Z`. Quem consulta é quem escolhe o idioma: a camada de áudio não guarda nenhuma configuração.
