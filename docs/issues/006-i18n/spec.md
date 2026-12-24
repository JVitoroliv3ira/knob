# Spec: idioma da interface

## Contexto

Todos os textos da interface estão em inglês, fixos no código. A entrega 003 deixou para a entrega de i18n a escolha do idioma e o arquivo de configuração.

## Objetivo

Mostrar a interface em inglês (`en`) ou português do Brasil (`pt-BR`). O Knob começa no idioma do sistema, o usuário troca por uma tecla e a escolha é lembrada.

## Requisitos

- **RF-001:** todo texto escrito pelo Knob na tela existe nos dois idiomas: abas, estados do dispositivo, `unknown`, linha de ações, rodapé, indicador de itens ocultos, carregamento, abas vazias, avisos, falhas com suas orientações e o aviso de tamanho mínimo.
- **RF-002:** sem escolha salva, o idioma vem da primeira variável preenchida entre `LC_ALL`, `LC_MESSAGES` e `LANG`. Um valor de português (`pt`, `pt_BR`, `pt_PT` etc.) usa `pt-BR`. Qualquer outro, inclusive `C`, `POSIX` ou nenhum, usa `en`.
- **RF-003:** `i` alterna entre os dois idiomas e redesenha a tela na hora. Funciona em qualquer estado, inclusive no aviso de tamanho, e aparece no rodapé.
- **RF-004:** a troca é salva em `$XDG_CONFIG_HOME/knob/config.json`, ou `~/.config/knob/config.json` sem a variável, no formato `{"language": "pt-BR"}`. A escolha salva vale mais que o sistema. O arquivo só é criado quando o usuário troca o idioma. Ao salvar, os outros campos do arquivo são preservados, e um `config.json` que seja link simbólico continua sendo link.
- **RF-005:** um arquivo que não pode ser lido, ou com conteúdo ou idioma inválido, não impede a abertura. O Knob usa o idioma do sistema e avisa na primeira linha, com a causa. Não são falhas: arquivo ausente, arquivo sem `language` (vale como sem escolha) e campos desconhecidos (são ignorados).
- **RF-006:** se a escolha não puder ser salva, o idioma muda mesmo assim, e a primeira linha avisa, com a causa.
- **RF-007:** os avisos de RF-005 e RF-006 seguem a regra dos avisos atuais: a próxima tecla os apaga, e `Updates paused` tem prioridade.
- **RF-008:** ao sair, o arquivo guarda a última escolha, mesmo com toques seguidos em `i` e com a saída logo depois. Se essa última gravação falhar com a tela já fechada, a causa vai para stderr, com o prefixo `knob:`, e o código de saída não muda.

## O que não é traduzido

- O nome `Knob`, as teclas e os nomes de dispositivos e portas.
- A causa das falhas, que vem do sistema ou do erro interno, em inglês.
- As mensagens em stderr com o prefixo `knob:`.

## Decisões

- **Traduções:** `github.com/nicksnyder/go-i18n/v2`, com um arquivo JSON por idioma embutido no executável. A dependência nova é justificada no `plan.md` e foi aprovada pelo usuário.
- **Tecla:** `i`, de idioma. `l` já muda o volume, então `L` confundiria. No rodapé em inglês, o texto é `i idiom`, por escolha do usuário, para combinar com a tecla e com `i idioma`. As mensagens de falha continuam com `language`.

## Fora de escopo

- Outros idiomas.
- Traduções fornecidas pelo usuário em tempo de execução.
- Flag de linha de comando para o idioma.
- Outras preferências no arquivo, como o tema.
- Ordenação dos dispositivos pelo idioma. A ordem alfabética atual (entrega 003) vale para os dois idiomas.

## Critérios de aceite

- **CA-001:** em cada idioma, cada tela (carregamento, lista, aba vazia, falha, atualizações pausadas, falha de alteração e tamanho mínimo) mostra só textos do Knob naquele idioma. (RF-001)
- **CA-002:** um teste falha se uma mensagem existir em um idioma e faltar no outro. (RF-001)
- **CA-003:** `LANG=pt_BR.UTF-8` abre em português. `LANG=fr_FR.UTF-8`, `C` e vazio abrem em inglês. `LC_ALL` prevalece sobre `LANG`. (RF-002)
- **CA-004:** `i` troca todos os textos, também no aviso de tamanho, e o rodapé mostra a tecla. (RF-003)
- **CA-005:** depois de `i` e `q`, o Knob reabre no idioma escolhido, mesmo com outro `LANG`. Sem tocar em `i`, nenhum arquivo é criado. (RF-004)
- **CA-006:** com o arquivo inválido ou ilegível, o Knob abre no idioma do sistema e mostra o aviso. A próxima tecla o apaga. (RF-005, RF-007)
- **CA-007:** se a gravação falhar, a tela muda de idioma e mostra o aviso. (RF-006, RF-007)
- **CA-008:** depois de um número ímpar de toques rápidos em `i`, o arquivo guarda o idioma mostrado na tela, também quando `q` vem logo em seguida. (RF-008)
- **CA-009:** o rodapé e as abas, em 60×15, e o aviso de tamanho, em 59×15, aparecem inteiros nos dois idiomas. (RF-001)
- **CA-010:** `make check` passa, e os testes não leem nem escrevem a configuração real do usuário.
- **CA-011:** com `{"language":"en","theme":"dark"}`, o Knob abre sem aviso, e `i` muda só o idioma e mantém `theme`. Com o arquivo como link simbólico, o link continua e o destino é atualizado. (RF-004, RF-005)
