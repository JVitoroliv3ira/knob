# Tasks: instalação com `make install`

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados.

## Task 1: alvo `install`

**Arquivos:** `Makefile`, `README.md`

- [x] Rodar `make install INSTALL_DIR=<pasta temporária>` e confirmar a falha: o alvo não existe.
- [x] Implementar `INSTALL_DIR` e `install`, e incluir `install` em `.PHONY`.
- [x] Conferir em pastas temporárias: pasta nova com espaço no nome, com aviso (CA-001); pasta no `PATH`, sem aviso (CA-002); erro de compilação em uma cópia do projeto, com o executável anterior intacto (CA-003).
- [x] Acrescentar ao README a seção "Instalação", depois de "Requisitos", com `make install`, a atualização pelo mesmo comando, `INSTALL_DIR` e a remoção com `rm ~/.local/bin/knob`. Dizer que a configuração fica em `~/.config/knob`. Incluir o comando na tabela.
- [x] Rodar `make help` e `make check` (CA-005).
- [x] Commit: `chore: Adiciona make install`

## Task 2: conclusão

**Arquivos:** `docs/issues/008-install/status.md`

- [ ] Rodar `make install` e abrir o `knob` a partir de outra pasta, saindo com `q` (CA-004).
- [ ] Escrever `status.md`.
- [ ] Commit: `docs: Conclui a instalação`
