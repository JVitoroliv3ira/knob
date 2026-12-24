# Spec: instalação com `make install`

## Contexto

Para usar o Knob fora da pasta do projeto, é preciso saber o comando do Go que instala em uma pasta do `PATH`. Ele não está no Makefile nem no README.

## Objetivo

Instalar e atualizar o Knob com `make install`, sem `sudo`, e explicar no README como instalar, atualizar e remover.

## Requisitos

- **RF-001:** `make install` compila o código atual e grava o executável `knob` em `~/.local/bin`, criando a pasta se ela não existir. Rodar de novo atualiza o programa.
- **RF-002:** `INSTALL_DIR` escolhe outra pasta, com caminho absoluto: `make install INSTALL_DIR=/outra/pasta`.
- **RF-003:** no fim, o comando mostra onde instalou. Se a pasta não estiver no `PATH`, mostra também um aviso, sem falhar e sem alterar a configuração do shell.
- **RF-004:** se a compilação falhar, o comando falha e o programa já instalado continua como estava.
- **RF-005:** o README explica como instalar, atualizar e remover, e lista `make install` nos comandos. `make help` também o lista.

## Fora de escopo

- `make uninstall`: remover é apagar um arquivo, e o README mostra qual.
- Instalação para todos os usuários, pacotes de distribuição, binários prontos e número de versão.

## Critérios de aceite

- **CA-001:** em uma pasta temporária que ainda não existe, `make install INSTALL_DIR=<pasta>` cria um `knob` executável, mostra o caminho e avisa que ela não está no `PATH`. (RF-001 a RF-003)
- **CA-002:** com a pasta no `PATH`, o aviso não aparece. (RF-003)
- **CA-003:** com um erro de compilação em uma cópia temporária do projeto, o comando falha e o executável anterior não muda. (RF-004)
- **CA-004:** `make install` atualiza `~/.local/bin/knob`, e o programa abre a partir de outra pasta. (RF-001)
- **CA-005:** `make help` e o README mostram o comando, e `make check` passa. (RF-005)
