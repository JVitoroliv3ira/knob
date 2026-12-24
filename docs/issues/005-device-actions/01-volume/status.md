# Status: volume e ganho

**Resultado:** `h` e `l` mudam o volume da saída e o ganho da entrada em 5 pontos, entre 0% e 150%. A tela mostra o valor confirmado pelo sistema, há aviso de falha e o encerramento espera a alteração em andamento. Dispositivo removido, Updates paused e tela de falha descartam os toques pendentes.

**Critérios:** CA-001 a CA-007 atendidos por testes. CA-009 atendido: `make check` passa e `go doc` não cita o backend. CA-008 não verificado.

**Verificação manual sem alterar o áudio:** com um `PATH` que só tem `pw-dump`, a tela carrega, `l` mostra `Could not change volume: audio tool not found: pactl`, e `l` seguido de `q` sai com código 0 sem processos restantes.

**Desvios do plano:**
- Na task 2, o teste e a implementação foram escritos antes da confirmação do vermelho. A falha foi verificada depois, removendo a implementação.
- O `run` passa `context.Background()` às alterações, como a task 5 pede. A task 4 passava o contexto do `run`, e a task 5 corrigiu isso.

**Pendências:**
- CA-008: volume real de uma saída e ganho de uma entrada. Depende de autorização do usuário, porque altera o áudio da máquina.
- Subentregas 02-mute e 03-default ainda não começaram.
