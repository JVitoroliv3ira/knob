# Plano: idioma da interface

> **Para agentes:** use `superpowers:executing-plans` ou `superpowers:subagent-driven-development` para executar as [tasks](tasks.md), marcando os checkboxes.

**Spec:** [spec.md](spec.md)

**Objetivo:** mostrar a interface em `en` ou `pt-BR`, escolhida pelo sistema, pela tecla `i` e pelo arquivo de configuração.

## Abordagem

Dois pacotes novos, um para o idioma e as traduções, outro para o arquivo. A TUI continua sem I/O: ler e gravar o arquivo ficam em `cmd/knob` e chegam à TUI como funções injetadas, do mesmo jeito que as alterações de áudio.

- **`internal/i18n`:** o tipo `Language`, a leitura do ambiente, a mensagem traduzida. As traduções são dois arquivos JSON embutidos com `go:embed`, lidos pelo go-i18n uma vez, com `sync.OnceValue`, e nunca alterados depois.
- **`internal/config`:** a leitura com validação, a gravação atômica (arquivo temporário e `os.Rename`), que preserva os campos que não conhece, e o `Store`, que mantém a ordem das gravações.
- **`internal/tui`:** toda string visível passa por `i18n.Message(lang, id, data)`. O zero value de `Language` vale como inglês, então os textos esperados pelos testes existentes não mudam, só as chamadas das funções que passam a receber o idioma. A exceção é o rodapé, que ganha `i idiom`.
- **Ordem dos dispositivos:** não muda. `internal/audio` não é alterado nesta entrega.
- **Gravação:** cada toque em `i` gera um comando com número crescente. `config.Store` ignora um número menor que o último recebido, assim a última escolha sempre vence, mesmo com comandos que terminam fora de ordem. Ao sair, `run` grava de novo uma escolha cuja gravação ainda não foi confirmada.

Alternativas descartadas:

- **Catálogo próprio em Go:** sem dependência, mas sem os arquivos de tradução que o usuário escolheu.
- **`x/text/message`:** a mensagem é uma chave de string, como no go-i18n, e a escolha foi go-i18n.
- **Gravar a cada toque sem número:** um toque mais antigo que termina depois poderia sobrescrever a última escolha.

## Dependência nova

- `github.com/nicksnyder/go-i18n/v2`, para carregar as traduções JSON e localizar mensagens com dados (`{{.Width}}`). Só a usamos na `internal/i18n`. Ela depende de `golang.org/x/text`, que o projeto já tem. Em um teste com a v2.7.0, o `go.mod` ganhou só essa linha, e o `x/text` não mudou de versão.
- Aprovação: dada pelo usuário em 2026-12-24.

## Arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `internal/i18n/language.go` | Novo. `Language`, `Parse`, `FromEnv`, `Other` |
| `internal/i18n/message.go` | Novo. `Message`, catálogos com `go:embed` |
| `internal/i18n/locales/en.json`, `pt-BR.json` | Novo. Os textos, com as mesmas chaves |
| `internal/config/config.go` | Novo. `Load`, `Save`, `Settings` |
| `internal/config/store.go` | Novo. `Store`, gravação em ordem |
| `internal/tui/language.go` | Novo. Tecla `i`, comando de gravação e aviso |
| `internal/tui/model.go`, `view.go`, `device.go`, `actions.go`, `list.go` | Textos pelo `Message`; `New` recebe opções |
| `cmd/knob/settings.go` | Novo. `settings` e o idioma inicial |
| `cmd/knob/main.go` | `main` lê a configuração, e `run` a recebe pronta, separada de `audioSystem`, e grava a escolha pendente ao sair |
| `docs/architecture/overview.md`, `tui.md`, `README.md` | Pacotes, tecla `i`, arquivo de configuração |

## Interfaces

    // internal/i18n/language.go
    type Language string

    const (
        English            Language = "en"
        BrazilianPortuguese Language = "pt-BR"
    )

    // Parse accepts exactly "en" or "pt-BR".
    func Parse(s string) (Language, error)

    // FromEnv reads LC_ALL, LC_MESSAGES and LANG, in that order. The first
    // non-empty value decides. Portuguese in any region gives pt-BR; anything else gives en.
    func FromEnv(getenv func(string) string) Language

    // Other returns the language the "i" key switches to.
    func (l Language) Other() Language

    // internal/i18n/message.go
    // Message returns the text of id in lang, with data filled into the template.
    // A missing id returns the id itself, and the zero Language means English.
    // A catalog that cannot be loaded panics: the files are embedded, so it is a
    // programming error, which the tests catch.
    func Message(lang Language, id string, data map[string]any) string

    // internal/config/config.go
    type Settings struct{ Language i18n.Language } // zero value: no saved choice

    // Load returns zero Settings, with a nil error, when the file does not exist or
    // has no language. It ignores the fields it does not know.
    // The errors of Load and Save start with the reason and end with the path, so
    // the notice, which is cut on the right, still shows the reason.
    func Load(path string) (Settings, error)

    // Save writes the file, creating its directory. It keeps the fields it does not
    // know, follows a symbolic link, and replaces the file in one rename. A file that
    // is not a JSON object is replaced; one that cannot be read is an error.
    func Save(path string, s Settings) error

    // internal/config/store.go
    // Store saves the settings in the order they were asked, whatever the order the
    // calls arrive in.
    type Store struct{ ... } // holds the path, the last seq received, a mutex
    func NewStore(path string) *Store
    func (s *Store) Save(seq int, settings Settings) error // seq below the last is ignored

    // internal/tui/model.go
    // Option configures New. The zero model is in English with no notice.
    type Option func(*model)
    func WithLanguage(lang i18n.Language) Option
    func WithSettingsErr(err error) Option   // shown as "Could not read settings" in the first line

    // Actions gains
    SaveLanguage func(seq int, lang i18n.Language) error

    // internal/tui/language.go
    type languageSavedMsg struct{ seq int; err error }
    // action gains actionLoadSettings and actionSaveLanguage
    // model gains lang, languageSeq, the number of the last save asked, and
    // languagePending, set by "i" and cleared by the answer to that save

    // UnsavedLanguage returns the choice of a finished program whose save has no
    // answer yet, with its number. ok is false when nothing is pending.
    func UnsavedLanguage(m tea.Model) (seq int, lang i18n.Language, ok bool)

    // cmd/knob/settings.go
    // settings is what the program knows about the language when it starts.
    type settings struct {
        lang i18n.Language
        err  error // why the saved choice could not be read, or nil
        save func(seq int, lang i18n.Language) error
    }

    // startupSettings reads the file in the directory configDir returns, and falls
    // back to the environment. main passes os.UserConfigDir and os.Getenv.
    func startupSettings(configDir func() (string, error), getenv func(string) string) settings

    // cmd/knob/main.go
    func run(stderr io.Writer, system audioSystem, prefs settings, opts ...tea.ProgramOption) int

    // savePending saves the choice the final model still has pending, and reports a
    // failure to stderr, because the screen is gone.
    func savePending(stderr io.Writer, final tea.Model, save func(int, i18n.Language) error)

## Decisões

- **Idioma inicial:** o arquivo vence o ambiente. Arquivo inválido vira `WithSettingsErr`, e o idioma cai para o do ambiente, como RF-005 pede.
- **Quem lê a configuração:** `main`, uma vez, com `startupSettings`. `run` recebe o resultado em `settings` e não lê arquivo nem ambiente. `audioSystem` continua só com áudio.
- **Caminho do arquivo:** `os.UserConfigDir()`, que no Linux segue `XDG_CONFIG_HOME` e depois `~/.config`. Se ele falhar, sem `HOME` ou com um caminho relativo, vale RF-005 na abertura e RF-006 na troca, com a mesma causa.
- **Gravação:** o número do comando vem de `m.commandSeq`, o mesmo contador do volume e do mudo, e fica guardado em `m.languageSeq`. Um `languageSavedMsg` com número diferente de `languageSeq` é ignorado. Comparar com `commandSeq` descartaria a falha se o usuário mudasse o volume logo depois de `i`.
- **Gravação ao sair:** o Bubble Tea não espera os comandos quando recebe `q`. Um comando que ainda não começou seria recusado por `changes`, e a escolha se perderia. Por isso, depois de `running.close()`, `run` consulta `tui.UnsavedLanguage` no modelo final e chama `save` com o mesmo número. `Store` aceita um número igual ao último, então repetir a gravação é inofensivo. Uma falha aqui vai para stderr e não muda o código de saída, porque a interface terminou bem.
- **Arquivo como objeto genérico:** `Load` e `Save` usam `map[string]json.RawMessage`, então nenhum campo desconhecido se perde. A ordem dos campos e a formatação podem mudar.
- **Arquivo inválido ao salvar:** um conteúdo que não é um objeto JSON é substituído, e isso o conserta. Um arquivo que existe mas não pode ser lido não é substituído: a gravação falha, para não apagar o que não foi visto.
- **Link simbólico:** `Save` resolve o caminho com `filepath.EvalSymlinks` e grava no destino. Um link quebrado é substituído por um arquivo.
- **Regras fora de `cmd/knob`:** a ordem das gravações fica em `internal/config`. Em `cmd/knob` fica só a montagem: qual valor inicial usar e a quem entregá-lo.
- **Falha de gravação:** o idioma muda na tela. O aviso usa `actionFailure` e o título `Could not save language`.
- **Teclas:** `i` troca o idioma e aparece no rodapé e no aviso de tamanho, sempre, como `t` aparece com cores. Não depende de estado de carregamento.
- **Traduções:** a tela usa o idioma do modelo em cada quadro. Nada é guardado renderizado.
- **Testes de `cmd/knob`:** a assinatura de `run` muda para receber `settings`. As chamadas existentes passam o zero value, que é inglês e sem erro, então o comportamento testado não muda.

## Restrições

As mesmas das entregas [001](../001-bootstrap/plan.md) a [005](../005-device-actions/03-default/plan.md): nada de I/O em `Update`, nenhum teste lê ou grava a configuração real, e o áudio real não é tocado.

## Pontos de atenção

- **Toques rápidos em `i` com gravações fora de ordem:** o arquivo guarda a última escolha (task 3).
- **`q` logo depois de `i`:** a escolha pendente é gravada antes de o programa terminar (task 6).
- **`LANG=pt_BR` com `LC_ALL` vazio:** `LC_ALL` vazio é tratado como ausente (task 1).
- **Arquivo com BOM ou idioma em minúsculas:** o arquivo é inválido, o Knob abre no idioma do ambiente e avisa (task 3).
- **Pasta de configuração que é um arquivo:** a gravação falha, o idioma muda na tela e o aviso aparece (tasks 3 e 5).
- **Troca de idioma com `Updates paused`:** a tecla funciona, e o aviso de pausa muda de idioma (task 5).
- **`i` seguido de uma tecla de áudio, com falha na gravação:** o aviso aparece mesmo assim (task 5).

## Riscos

- Um texto em português mais longo pode ser cortado. A tabela da task 2 fixa os textos antes do código, e `TestTextsFitSmallestScreen` confere as larguras.
- Dois Knobs abertos ao mesmo tempo gravam no mesmo arquivo. Vale a última gravação.

## Validação

`make check` em cada task. Na task 7, conferência em pseudo-terminal de 60×15 com `LANG=en_US.UTF-8` e `LANG=pt_BR.UTF-8`, usando um `XDG_CONFIG_HOME` temporário. Nenhuma alteração de áudio é necessária.
