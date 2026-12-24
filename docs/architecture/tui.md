# Camada de interface

`internal/tui` segue The Elm Architecture (TEA), com o Bubble Tea.

## Papéis

| Parte | Faz | Não faz |
| --- | --- | --- |
| Model | Guarda o estado da interface | Guardar texto já renderizado |
| Update | Recebe mensagens e devolve o novo estado | Executar I/O ou bloquear |
| Commands | Executam operações externas e devolvem mensagens | Alterar o Model diretamente |
| View | Transforma o estado em texto | Alterar estado ou consultar o sistema |

## Regras

- Toda chamada à camada de áudio acontece em um `tea.Cmd`, e seu resultado volta como mensagem.
- Represente carregamento, sucesso e falha como estados explícitos.
- Calcule o layout em funções puras, separadas da aplicação de estilos.
- Concentre os estilos do Lip Gloss em um só lugar.
- Remova sequências de controle dos textos vindos do sistema antes de exibi-los.
- Meça textos pela largura exibida no terminal, não por bytes ou caracteres.
- Não use apenas cor para transmitir informação.
- Toda ação precisa funcionar pelo teclado, e sair deve ser sempre possível.

## Testes

- Teste o Update enviando mensagens e verificando o comportamento resultante.
- Teste a View pelo conteúdo relevante, evitando comparar a tela inteira.
- Substitua a camada de áudio por um fake simples.
