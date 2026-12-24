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
