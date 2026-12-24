# Tasks: idioma da interface

[Spec](spec.md) · [Plano](plan.md)

Cada task termina em um commit que inclui seus checkboxes marcados, depois de `make check` passar. Os textos traduzidos entram junto com a tela que os usa, e a task 7 só revisa a documentação e a conferência final.

## Task 1: tipo de idioma

**Arquivos:** `internal/i18n/language.go`, `language_test.go`

**Produz:** `Language`, `Parse`, `FromEnv`, `Other`

- [x] Escrever `TestParse`: `en` e `pt-BR` são aceitos; `pt-br`, `pt`, `pt_BR`, `fr` e vazio são recusados com erro.
- [x] Escrever `TestFromEnv` como tabela. Cada linha é um ambiente, e o resultado é `en` ou `pt-BR`:

| Ambiente | Resultado |
| --- | --- |
| `LANG=pt_BR.UTF-8` | `pt-BR` |
| `LANG=pt` | `pt-BR` |
| `LANG=pt_PT.UTF-8` | `pt-BR` |
| `LANG=pt_BR@euro` | `pt-BR` |
| `LC_ALL=fr_FR.UTF-8`, `LANG=pt_BR.UTF-8` | `en` |
| `LC_ALL=""`, `LANG=pt_BR.UTF-8` | `pt-BR` |
| `LC_MESSAGES=pt_BR.UTF-8`, `LANG=en_US.UTF-8` | `pt-BR` |
| `LANG=C`, `LANG=POSIX`, `LANG=C.UTF-8` | `en` |
| `LANG=fr_FR.UTF-8` | `en` |
| `LANG=ptx_X` | `en` (o prefixo é `pt`, mas não separado por `_`, `-`, `.` ou `@`) |
| sem variáveis | `en` |

- [x] Escrever `TestOther`: `en` → `pt-BR`, `pt-BR` → `en`, e zero → `pt-BR`, porque o zero value vale como inglês.
- [x] Rodar `go test ./internal/i18n` e confirmar a falha.
- [x] Implementar. `FromEnv` separa o prefixo em `_`, `-`, `.` ou `@`, e compara sem diferenciar maiúsculas.
- [x] Rodar `go test -race ./internal/i18n` e confirmar que passa.
- [x] Commit: `feat: Define os idiomas da interface`

## Task 2: textos traduzidos

**Arquivos:** `internal/i18n/message.go`, `message_test.go`, `locales/en.json`, `locales/pt-BR.json`, `go.mod`, `go.sum`

**Consome:** `Language`

**Produz:** `Message`

- [x] Escrever `TestMessage`: `Message(pt-BR, "loading", nil)` devolve `Carregando dispositivos…`; a chave que não existe devolve a própria chave; `Message(zero, ...)` usa inglês; um dado vai para o template (`"notice.resize"` com `Width` e `Height`).
- [x] Escrever `TestCatalogsMatch` (CA-002): as chaves de `en.json` e `pt-BR.json` são iguais, nenhum texto está vazio, e cada chave usa os mesmos campos (`{{.Count}}`, `{{.Width}}`) nos dois.
- [x] Rodar `go test ./internal/i18n` e confirmar a falha.
- [x] Criar os dois JSON com exatamente estes textos. Os em inglês são os atuais da TUI, mais os três novos (`error.settings`, `error.save_language` e `key.language`):

| Chave | Inglês | Português |
| --- | --- | --- |
| `loading` | `Loading devices…` | `Carregando dispositivos…` |
| `tab.outputs` | `Outputs` | `Saídas` |
| `tab.inputs` | `Inputs` | `Entradas` |
| `empty.outputs` | `No output devices` | `Nenhum dispositivo de saída` |
| `empty.inputs` | `No input devices` | `Nenhum dispositivo de entrada` |
| `state.default` | `default` | `padrão` |
| `state.default_unknown` | `default unknown` | `padrão desconhecido` |
| `state.muted` | `muted` | `mudo` |
| `state.mute_unknown` | `mute unknown` | `mudo desconhecido` |
| `volume.unknown` | `unknown` | `desconhecido` |
| `action.volume` | `h/l volume` | `h/l volume` |
| `action.gain` | `h/l gain` | `h/l ganho` |
| `action.mute` | `m mute` | `m mudo` |
| `action.default` | `d default` | `d padrão` |
| `hidden.above` | `↑ {{.Count}} more` | `↑ mais {{.Count}}` |
| `hidden.below` | `↓ {{.Count}} more` | `↓ mais {{.Count}}` |
| `paused` | `Updates paused · reconnecting…` | `Atualizações pausadas · reconectando…` |
| `failure.title` | `Could not read audio devices` | `Não foi possível ler os dispositivos de áudio` |
| `failure.install_tool` | `Install the missing audio tool.` | `Instale a ferramenta de áudio que falta.` |
| `failure.service` | `Check that the audio service is running.` | `Verifique se o serviço de áudio está em execução.` |
| `failure.timeout` | `The audio service did not respond in time.` | `O serviço de áudio não respondeu a tempo.` |
| `failure.response` | `The audio service sent an unexpected response.` | `O serviço de áudio enviou uma resposta inesperada.` |
| `error.volume` | `Could not change volume` | `Falha ao mudar o volume` |
| `error.mute` | `Could not mute` | `Falha ao silenciar` |
| `error.unmute` | `Could not unmute` | `Falha ao reativar o som` |
| `error.default` | `Could not set default` | `Falha ao definir o padrão` |
| `error.settings` | `Could not read settings` | `Falha ao ler a configuração` |
| `error.save_language` | `Could not save language` | `Falha ao salvar o idioma` |
| `notice.title` | `Terminal too small` | `Terminal muito pequeno` |
| `notice.resize` | `Resize to at least {{.Width}}×{{.Height}}` | `Aumente para pelo menos {{.Width}}×{{.Height}}` |
| `notice.current` | `Current size: {{.Width}}×{{.Height}}` | `Tamanho atual: {{.Width}}×{{.Height}}` |
| `key.move` | `j/k move` | `j/k mover` |
| `key.tab` | `tab switch` | `tab alternar` |
| `key.theme` | `t theme` | `t tema` |
| `key.language` | `i idiom` | `i idioma` |
| `key.quit` | `q quit` | `q sair` |

  As chaves `error.*` usam `Falha ao …`, e não `Não foi possível …`, porque dividem a primeira linha com a causa. Em 60 colunas, sobram pelo menos 24 para ela.
- [x] Implementar `Message` com `i18n.NewBundle`, `RegisterUnmarshalFunc("json", json.Unmarshal)`, `LoadMessageFileFS` sobre `go:embed` e um `Localizer` por idioma, montados uma vez com `sync.OnceValue`. Uma chave ausente devolve a chave, e o zero value vira inglês. Um catálogo embutido que não carrega causa `panic`, por ser erro de programação.
- [x] Rodar `go test -race ./internal/i18n` e confirmar que passa.
- [x] Conferir o diff de `go.mod` e `go.sum` e listar os módulos novos na mensagem do commit.
- [x] Commit: `feat: Adiciona os textos em inglês e português`

## Task 3: arquivo de configuração

**Arquivos:** `internal/config/config.go`, `store.go`, `config_test.go`, `store_test.go`

**Consome:** `i18n.Parse`

**Produz:** `Settings`, `Load`, `Save`, `Store`

- [ ] Escrever `TestLoad` com `t.TempDir()`, como tabela:

| Arquivo | Resultado |
| --- | --- |
| não existe | zero `Settings`, erro `nil` |
| `{"language":"pt-BR"}` | `pt-BR` |
| `{"language":"en"}` | `en` |
| `{"language":"pt-BR","theme":"dark"}` | `pt-BR` (campo desconhecido ignorado) |
| `{}` e `{"theme":"dark"}` | zero `Settings`, erro `nil` (sem escolha) |
| `{"language":"pt-br"}`, `{"language":"fr"}` | erro |
| `{"language":""}`, `{"language":null}`, `{"language":1}` | erro |
| `null`, `[]` | erro (não é um objeto) |
| começa com BOM (`\ufeff`) | erro |
| JSON truncado, ou com conteúdo depois do objeto | erro |
| conteúdo vazio | erro |
| o caminho é uma pasta | erro |

- [ ] Escrever `TestSave` como tabela, conferindo o arquivo final e que nenhum temporário sobra na pasta:

| Antes | Depois de salvar `pt-BR` |
| --- | --- |
| sem a pasta | pasta e arquivo criados, com `language` em `pt-BR` |
| `{"language":"en","theme":{"name":"dark"}}` | `language` em `pt-BR`, `theme` igual (CA-011) |
| JSON truncado, ou `null` | só `language`, em `pt-BR` |
| link simbólico para outro arquivo | o link continua, e o destino tem `pt-BR` (CA-011) |
| link simbólico quebrado | arquivo normal, com `pt-BR` |

- [ ] Escrever `TestSaveFailure`: a pasta pai é um arquivo; `Save` devolve um erro que começa pelo motivo e termina com o caminho. Outro caso, com `config.json` sendo uma pasta, também devolve erro, não altera a pasta e não deixa temporário.
- [ ] Escrever `TestStoreKeepsLatest`: gravações com números 2, 1 e 3 deixam o arquivo com a escolha do número 3, em qualquer ordem de chegada. Um número menor que o último recebido não escreve nada, mesmo que a última gravação tenha falhado. Um número igual grava de novo (CA-008).
- [ ] Rodar `go test ./internal/config` e confirmar a falha.
- [ ] Implementar. `Load` e `Save` leem o arquivo com `os.ReadFile` e `json.Unmarshal` em `map[string]json.RawMessage`. `Save` resolve o link com `filepath.EvalSymlinks`, troca só `language`, escreve com `os.CreateTemp` na pasta do destino, depois `os.Rename`, e apaga o temporário se algo falhar. Os erros usam `fmt.Errorf("%w: %s", reason, path)`, com o motivo tirado de `*fs.PathError` ou `*os.LinkError`. O título do aviso já diz qual operação falhou.
- [ ] Rodar `go test -race ./internal/config` e confirmar que passa.
- [ ] Commit: `feat: Lê e grava a escolha de idioma`

## Task 4: textos na tela

**Arquivos:** `internal/tui/model.go`, `view.go`, `device.go`, `actions.go`, `list.go`, `view_test.go`, `device_test.go`, `list_test.go`

**Consome:** `Message`, `Language`

**Produz:** `Option`, `WithLanguage`

- [ ] Escrever `TestWithLanguage` com a tela em `pt-BR` de 80×24 e uma lista com duas saídas: aparecem `Saídas 2`, `Carregando dispositivos…` antes da lista, `padrão` e `mudo` nos estados, `Atualizações pausadas · reconectando…` com pausa, `Não foi possível ler os dispositivos de áudio` na falha, e `Terminal muito pequeno` no aviso de 59×15. Os textos vêm das chaves da task 2.
- [ ] Escrever `TestScreensInEachLanguage` como tabela de telas × idiomas (CA-001): carregamento, lista com itens ocultos, estados e volume desconhecidos, linha de ações nas duas abas, aba vazia, falha com cada orientação, atualizações pausadas, cada falha de alteração e tamanho mínimo. Cada caso confere os textos esperados e que os do outro idioma não aparecem, exceto `h/l volume`, igual nos dois. Um caso que mostra uma chave, como `tab.outputs`, falha.
- [ ] Escrever `TestTextsFitSmallestScreen` (CA-009): nos dois idiomas, com cores e mais de um dispositivo, o rodapé e as abas aparecem inteiros em 60×15, e o aviso de tamanho, em 59×15.
- [ ] Escrever `TestWithLanguageFallsBackToEnglish`: sem `WithLanguage`, a tela segue em inglês e nenhum texto de `pt-BR` aparece.
- [ ] Rodar `go test ./internal/tui` e confirmar a falha por `WithLanguage` não existir.
- [ ] Implementar `Option` e `New(updates, actions, opts ...Option)`. Trocar cada texto fixo de `view.go`, `device.go`, `actions.go` e `list.go` por `i18n.Message(m.lang, id, data)`. As funções que geram texto recebem o idioma por parâmetro, sem variável global. `renderVolume` passa a medir `unknown` com `lipgloss.Width`, e não com `len`.
- [ ] Rodar `go test -race ./internal/tui` e confirmar que todos os testes existentes continuam passando sem mudança nos valores esperados. Só mudam as chamadas de funções que ganharam o idioma, como `deviceState`, `renderDevice` e `hiddenLabel`.
- [ ] Commit: `feat: Mostra os textos da tela no idioma escolhido`

## Task 5: tecla `i`

**Arquivos:** `internal/tui/language.go`, `language_test.go`, `model.go`, `view.go`, `actions.go`, `view_test.go`

**Consome:** `Language.Other`, `Option`, `Actions`

**Produz:** `WithSettingsErr`, `UnsavedLanguage`, `Actions.SaveLanguage`, `languageSavedMsg`, `actionLoadSettings`, `actionSaveLanguage`

- [ ] Escrever `TestLanguageKey`:
  - `i` troca `en` por `pt-BR` e de volta, e a tela troca de texto na hora, inclusive no aviso de tamanho 59×15;
  - a linha de atalhos mostra `i idiom` em todos os estados;
  - `i` com `Updates paused` e com a tela de falha troca o idioma;
  - a ordem das listas e a seleção de cada aba não mudam com a troca.
- [ ] Escrever `TestLanguageSave`: cada `i` devolve um comando que chama `SaveLanguage` com o número do comando e o idioma. A mensagem de sucesso não muda nada. Uma mensagem de uma gravação anterior à última é ignorada. Com `i` seguido de `l`, a falha da gravação ainda aparece. Uma falha vira `Could not save language: <causa>` na primeira linha, e a próxima tecla a apaga (CA-007).
- [ ] Escrever `TestUnsavedLanguage` como tabela: sem `i`, nada pendente; depois de `i`, o idioma e o número da gravação; depois da resposta, com sucesso ou falha, nada pendente; depois de dois `i` e só a primeira resposta, o segundo continua pendente.
- [ ] Escrever `TestSettingsErrorNotice`: `WithSettingsErr` mostra `Could not read settings: <causa>` na primeira linha ao abrir, e a próxima tecla a apaga (RF-005). Com `Updates paused`, só a pausa aparece (RF-007). Em 60 colunas e em português, o começo da causa continua visível.
- [ ] Rodar `go test ./internal/tui` e confirmar a falha.
- [ ] Atualizar em `TestViewColors` os rodapés esperados, que ganham `i idiom` (RF-003).
- [ ] Implementar. `i` troca `m.lang` e devolve o comando de gravação. O número sai de `m.commandSeq` e fica em `m.languageSeq`, com o qual a resposta é comparada. `m.languagePending` liga com `i` e desliga com essa resposta. `languageSavedMsg` com erro vira `actionFailure`.
- [ ] Rodar `go test -race ./internal/tui` e confirmar que passa.
- [ ] Commit: `feat: Troca o idioma com i`

## Task 6: ligação em `cmd/knob`

**Arquivos:** `cmd/knob/settings.go`, `settings_test.go`, `main.go`, `main_test.go`

**Consome:** `config.Load`, `config.Store`, `tui.UnsavedLanguage`, `i18n.FromEnv`, `tui.WithLanguage`, `tui.WithSettingsErr`, `Actions.SaveLanguage`

**Produz:** `settings`, `startupSettings`

- [ ] Escrever `TestStartupSettings` como tabela, com `t.TempDir()` e um `getenv` falso: arquivo com `pt-BR` vence `LANG=en_US`; arquivo ausente usa o ambiente, sem erro e sem criar nada; arquivo inválido usa o ambiente e devolve o erro; `configDir` com erro usa o ambiente, devolve o erro, e `save` falha com a mesma causa.
- [ ] Escrever `TestSettingsSurviveRestart` (CA-005): depois de `save` com `pt-BR`, um novo `startupSettings` na mesma pasta, com `LANG=en_US.UTF-8`, devolve `pt-BR`.
- [ ] Escrever `TestRunLanguage` (CA-005), com um `save` falso em `settings` e nada em disco: `i` a partir de `pt-BR` chama `save` com `en`, o que prova que o idioma inicial chegou à TUI; `i` a partir do zero value chama com `pt-BR`; `iiiq` de uma vez termina com a última chamada em `pt-BR` (CA-008); só `q` não chama `save`.
- [ ] Escrever `TestSavePending`: uma escolha pendente é gravada com o seu número; sem escolha pendente, `save` não é chamado; uma falha aparece em stderr com o prefixo `knob:`. O teste chama a função direto, com um modelo que recebeu `i` e nenhuma resposta, para não depender do momento em que o comando roda.
- [ ] Ajustar as chamadas de `run` nos testes existentes para passar `settings{}`. Nenhum valor esperado muda.
- [ ] Rodar `go test ./cmd/knob` e confirmar a falha.
- [ ] Implementar. `startupSettings` monta `save` sobre `config.Store`. `main` chama `startupSettings(os.UserConfigDir, os.Getenv)` uma vez e passa o resultado a `run`. `watchDevices` não muda. `run` cria a TUI com `WithLanguage` e `WithSettingsErr`, e a gravação passa por `changes`, para que o programa espere por ela ao sair. Depois de `running.close()`, `savePending(stderr, final, prefs.save)` grava a escolha que `tui.UnsavedLanguage` ainda devolver.
- [ ] Rodar `go test -race ./cmd/knob` e confirmar que passa.
- [ ] Rodar `make check`.
- [ ] Commit: `feat: Liga o idioma salvo à inicialização`

## Task 7: documentação e conferência

**Arquivos:** `README.md`, `docs/architecture/overview.md`, `tui.md`, `docs/issues/006-i18n/status.md`

- [ ] Atualizar `overview.md`: os pacotes `internal/i18n` e `internal/config`, e as dependências `cmd/knob` → `config`, `i18n`; `config` → `i18n`; e `tui` → `i18n`. Registrar em `Decisões` que a configuração fica fora da TUI.
- [ ] Atualizar `tui.md`: a tecla `i`, o aviso de configuração, e o fato de que o texto é pelo `Message`, com o idioma no modelo.
- [ ] Atualizar `README.md`: o idioma, a tecla `i`, e o arquivo de configuração.
- [ ] Conferência em pseudo-terminal de 60×15, com `XDG_CONFIG_HOME` temporário, `LANG=en_US.UTF-8` e `LANG=pt_BR.UTF-8`: os textos aparecem inteiros, e o arquivo é criado só depois de `i`. Sem tocar no áudio.
- [ ] Rodar `make check`.
- [ ] Escrever `status.md` (até 15 linhas) com o resultado, os critérios atendidos, os desvios e as pendências.
- [ ] Commit: `docs: Conclui o idioma da interface`
