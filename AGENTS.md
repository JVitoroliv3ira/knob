# Knob

## Visão geral

O Knob é uma interface de terminal (TUI) leve para gerenciar dispositivos de entrada e saída de áudio, sem depender de aplicativos gráficos.

Stack:

- **Go:** aplicação e regras de negócio.
- **Bubble Tea:** estado e interação da TUI, no padrão Model, Update e View.
- **Lip Gloss:** estilo e layout no terminal.

## Idioma

- Conteúdo dos arquivos `.md` e mensagens de commit: português do Brasil.
- Código, identificadores, comentários, textos da interface e nomes de pastas e arquivos: inglês.

## Processo

O projeto segue Spec-Driven Development (SDD): nenhum código é escrito antes de a spec, o plano e as tasks serem aprovados pelo usuário.

Este é um projeto pessoal para aprender SDD: todo o trabalho acontece na `main`, sem gitflow.

### Estrutura das entregas

Cada pasta em `docs/issues/` é uma entrega incremental, dividida em subentregas numeradas:

```text
docs/issues/
└── 001-delivery-name/
    ├── 01-subdelivery-name/
    │   ├── spec.md
    │   ├── plan.md
    │   ├── tasks.md
    │   └── status.md
    └── 02-another-subdelivery/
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
5. Rodar a [validação completa](docs/guardrails/testing.md#validação-completa), escrever `status.md` e commitar.

Se a implementação contrariar a spec ou o plano, pare, atualize o documento e só então continue. Conclua uma subentrega antes de especificar a próxima.

### Skills do superpowers

Os caminhos acima substituem `docs/superpowers/`. O design do brainstorming vai para `spec.md`. O plano de implementação vai para `plan.md`, com os passos em `tasks.md`.

## Guardrails

Regras obrigatórias. Leia o arquivo indicado antes de cada tipo de trabalho:

| Arquivo | Quando ler |
| --- | --- |
| [Agente](docs/guardrails/agent.md) | Antes de qualquer alteração no repositório |
| [Código](docs/guardrails/code.md) | Antes de planejar, escrever ou revisar código |
| [Testes](docs/guardrails/testing.md) | Antes de escrever testes ou concluir uma subentrega |

## Arquitetura

| Arquivo | Quando ler |
| --- | --- |
| [Visão geral](docs/architecture/overview.md) | Antes de escrever um `plan.md` ou criar um pacote |
| [Camada de áudio](docs/architecture/audio.md) | Antes de alterar `internal/audio` |
| [Camada de interface](docs/architecture/tui.md) | Antes de alterar `internal/tui` |

Se uma entrega mudar a arquitetura, proponha a mudança no `plan.md` e atualize esses arquivos na mesma entrega.
