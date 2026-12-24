# Status: idioma da interface

**Resultado:** a interface funciona em inglês e português do Brasil. O Knob abre no idioma salvo ou no do sistema, e `i` troca e salva. `make check` passa.

## Critérios

- **CA-001 a CA-004, CA-006 a CA-009 e CA-011:** atendidos, com testes automatizados.
- **CA-005:** atendido por teste e pela conferência com o programa real em 60×15, nos dois idiomas: o arquivo só surge depois de `i`, e a escolha vale ao reabrir com outro `LANG`.
- **CA-010:** atendido. Os testes usam pastas temporárias e ambiente falso, e `~/.config/knob` não foi criado.

## Desvios

- `TestWithLanguage` e `TestWithLanguageFallsBackToEnglish` foram reunidos em `TestScreensInEachLanguage`, que cobre as mesmas telas. O `tasks.md` foi atualizado.

## Pendências

- Com dois Knobs abertos, vale a última gravação. O rodapé em inglês usa `i idiom` por escolha do usuário.
