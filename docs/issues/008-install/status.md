# Status: instalação com `make install`

**Resultado:** `make install` instala e atualiza o Knob em `~/.local/bin`, ou em `INSTALL_DIR`, e o README explica como instalar, atualizar e remover. `make check` passa.

## Critérios

- **CA-001 a CA-003:** atendidos, conferidos à mão em pastas temporárias: pasta nova com espaço no nome, pasta no `PATH` e erro de compilação em uma cópia do projeto, com o executável anterior intacto.
- **CA-004:** atendido. O programa instalado abriu a partir de `/`, e a configuração não mudou.
- **CA-005:** atendido.

## Desvios

Nenhum.

## Pendências

- O alvo `install` não tem teste automatizado, como o resto do Makefile.
