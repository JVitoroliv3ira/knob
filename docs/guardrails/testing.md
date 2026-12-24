# Guardrails de testes

## TDD

1. **Red:** escreva um teste para o comportamento e confirme que ele falha pelo motivo esperado.
2. **Green:** implemente o mínimo para o teste passar.
3. **Refactor:** melhore o código com os testes passando.

Correções de bug também começam por um teste que reproduz o problema.

## Regras

- Use o pacote `testing` padrão, com os arquivos `*_test.go` ao lado do código testado.
- Teste comportamento, não detalhes de implementação.
- Cubra erros e casos de borda, não só o caminho feliz.
- Use testes orientados a tabela quando vários cenários compartilham a mesma lógica.
- Mantenha os testes determinísticos: sem hardware, serviço de áudio, rede ou esperas por tempo real.
- Prefira fakes simples a frameworks de mock.
- Nunca altere um teste só para fazer a implementação passar. Se o comportamento esperado mudou, a spec muda primeiro.

## Validação completa

Antes de concluir uma subentrega, todos os comandos devem passar, e `gofmt` não deve listar arquivos:

```sh
go test ./...
go test -race ./...
go vet ./...
go build ./...
gofmt -l .
```
