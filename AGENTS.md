# Knob

## Visão geral

O Knob é uma interface de terminal (TUI) leve para gerenciar dispositivos de entrada e saída de áudio, sem depender de aplicativos gráficos.

Stack:

- **Go:** aplicação e regras de negócio.
- **Bubble Tea:** estado e interação da TUI, no padrão Model, Update e View.
- **Lip Gloss:** estilo e layout no terminal.

## Idioma

- Arquivos `.md` e mensagens de commit: português do Brasil.
- Código, identificadores, comentários e textos da interface: inglês.

## Processo

O projeto segue Spec-Driven Development (SDD): nenhum código é escrito antes de a spec, o plano e as tasks serem aprovados pelo usuário.

### Estrutura das entregas

Cada pasta em `docs/issues/` é uma entrega incremental, dividida em subentregas numeradas:

```text
docs/issues/
└── 001-nome-da-entrega/
    ├── 01-nome-da-subentrega/
    │   ├── spec.md
    │   ├── plan.md
    │   ├── tasks.md
    │   └── status.md
    └── 02-outra-subentrega/
```

Uma entrega pequena, sem subdivisão, guarda os quatro arquivos direto na própria pasta.

| Arquivo | Responde | Conteúdo |
| --- | --- | --- |
| `spec.md` | O quê e por quê | Contexto, objetivo, fora de escopo, requisitos e critérios de aceite verificáveis |
| `plan.md` | Como | Abordagem escolhida e alternativas, arquivos e interfaces, riscos e validação |
| `tasks.md` | Em que ordem | Checklist de tasks pequenas, cada uma com teste, implementação e verificação |
| `status.md` | O que resultou | Até cerca de 15 linhas: resultado, critérios atendidos, desvios do plano e pendências |

O `status.md` só é criado na conclusão. Durante o trabalho, o andamento fica nos checkboxes de `tasks.md`.

### Fluxo por subentrega

1. Escrever `spec.md` e esperar a aprovação do usuário.
2. Escrever `plan.md` e `tasks.md` e esperar a aprovação do usuário.
3. Commitar os documentos antes de qualquer código.
4. Implementar uma task por vez com TDD, marcando o checkbox no mesmo commit do código.
5. Rodar a validação completa, escrever `status.md` e commitar.

Se a implementação contrariar a spec ou o plano, pare, atualize o documento e só então continue. Conclua uma subentrega antes de especificar a próxima.

### Skills do superpowers

Os caminhos acima substituem `docs/superpowers/`. O design do brainstorming vai para `spec.md`. O plano de implementação vai para `plan.md`, com os passos em `tasks.md`.

## Qualidade do código

- Cada função faz uma coisa. Separe cálculo de layout, estado e renderização.
- Não mantenha código morto, camadas de compatibilidade ou abstrações sem uso atual.
- Use tipos nomeados para estados do domínio, em vez de índices como `0` e `1`.
- A TUI não conhece comandos nem formatos do backend de áudio.
- Trate erros com contexto e nunca os descarte em silêncio.
- Justifique no `plan.md` qualquer dependência nova.

## Testes

- TDD é obrigatório: escreva um teste que falha antes de implementar uma funcionalidade ou corrigir um bug.
- Use o pacote `testing` padrão, com os arquivos `*_test.go` ao lado do código testado.
- Teste comportamento, não detalhes de implementação, incluindo erros e casos de borda.
- Mantenha os testes determinísticos e independentes de hardware e de serviço de áudio.
- Prefira fakes simples a frameworks de mock.
- Nunca altere um teste só para fazer a implementação passar.

## Validação

Antes de concluir uma subentrega, todos os comandos devem passar, e `gofmt` não deve listar arquivos:

```sh
go test ./...
go test -race ./...
go vet ./...
go build ./...
gofmt -l .
```
