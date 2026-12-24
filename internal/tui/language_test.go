package tui

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

// screenInLanguages is a screen, with the texts it shows in each language.
type screenInLanguages struct {
	name string
	msgs []tea.Msg
	// key, when set, asks for a change, which fails with "boom".
	key    rune
	en, pt []string
}

// languageScreens covers every text of the interface.
func languageScreens() []screenInLanguages {
	large := []tea.Msg{colorProfile(colorprofile.TrueColor), resize(80, 24)}
	on := func(msgs ...tea.Msg) []tea.Msg { return append(slices.Clone(large), msgs...) }
	list := func(devices ...audio.Device) tea.Msg { return updateMsg{Devices: devices} }
	failure := func(err error) []tea.Msg { return on(updateMsg{Err: err}) }

	muted := output("Speakers", true)
	muted.Muted = boolPtr(true)
	unread := output("Speakers", false)
	unread.Default, unread.Muted, unread.Volume = nil, nil, nil
	many := outputsOf("c", "a", "b", "c", "d", "e", "f")

	return []screenInLanguages{
		{name: "loading", msgs: large,
			en: []string{"Loading devices…", "[Outputs]", "Inputs", "tab switch · t theme"},
			pt: []string{"Carregando dispositivos…", "[Saídas]", "Entradas", "tab alternar · t tema"}},
		{name: "list", msgs: on(list(muted, output("TV", false))),
			en: []string{"[Outputs 2]", "Inputs 0", "default · muted", "h/l volume · m mute", "j/k move", "q quit"},
			pt: []string{"[Saídas 2]", "Entradas 0", "padrão · mudo", "h/l volume · m mudo", "j/k mover", "q sair"}},
		{name: "hidden devices", msgs: []tea.Msg{resize(80, 15), list(many...)},
			en: []string{"↑ 1 more · ↓ 3 more"},
			pt: []string{"↑ mais 1 · ↓ mais 3"}},
		{name: "unknown state", msgs: on(list(unread)),
			en: []string{"default unknown · mute unknown", "  unknown ", "d default"},
			pt: []string{"padrão desconhecido · mudo desconhecido", "  desconhecido ", "d padrão"}},
		{name: "inputs", msgs: on(list(input("Mic", false)), tabKey),
			en: []string{"[Inputs 1]", "h/l gain · m mute · d default"},
			pt: []string{"[Entradas 1]", "h/l ganho · m mudo · d padrão"}},
		{name: "no outputs", msgs: on(list()),
			en: []string{"No output devices"}, pt: []string{"Nenhum dispositivo de saída"}},
		{name: "no inputs", msgs: on(list(), tabKey),
			en: []string{"No input devices"}, pt: []string{"Nenhum dispositivo de entrada"}},
		{name: "tool not found", msgs: failure(audio.ErrToolNotFound),
			en: []string{"Could not read audio devices", "Install the missing audio tool."},
			pt: []string{"Não foi possível ler os dispositivos de áudio", "Instale a ferramenta de áudio que falta."}},
		{name: "service unavailable", msgs: failure(audio.ErrServiceUnavailable),
			en: []string{"Check that the audio service is running."},
			pt: []string{"Verifique se o serviço de áudio está em execução."}},
		{name: "timeout", msgs: failure(audio.ErrTimeout),
			en: []string{"The audio service did not respond in time."},
			pt: []string{"O serviço de áudio não respondeu a tempo."}},
		{name: "invalid response", msgs: failure(audio.ErrInvalidResponse),
			en: []string{"The audio service sent an unexpected response."},
			pt: []string{"O serviço de áudio enviou uma resposta inesperada."}},
		{name: "paused", msgs: on(list(muted), updateMsg{Err: errors.New("boom")}),
			en: []string{"Updates paused · reconnecting…"}, pt: []string{"Atualizações pausadas · reconectando…"}},
		{name: "volume failure", msgs: on(list(muted)), key: 'l',
			en: []string{"Could not change volume: boom"}, pt: []string{"Falha ao mudar o volume: boom"}},
		{name: "mute failure", msgs: on(list(output("TV", false))), key: 'm',
			en: []string{"Could not mute: boom"}, pt: []string{"Falha ao silenciar: boom"}},
		{name: "unmute failure", msgs: on(list(muted)), key: 'm',
			en: []string{"Could not unmute: boom"}, pt: []string{"Falha ao reativar o som: boom"}},
		{name: "default failure", msgs: on(list(output("TV", false))), key: 'd',
			en: []string{"Could not set default: boom"}, pt: []string{"Falha ao definir o padrão: boom"}},
		{name: "size notice", msgs: []tea.Msg{colorProfile(colorprofile.TrueColor), resize(59, 15)},
			en: []string{"Terminal too small", "Resize to at least 60×15", "Current size: 59×15", "t theme"},
			pt: []string{"Terminal muito pequeno", "Aumente para pelo menos 60×15", "Tamanho atual: 59×15", "t tema"}},
	}
}

// show returns the screen as plain text, on a model made with opts.
func (s screenInLanguages) show(opts ...Option) string {
	f := &fakeVolume{err: errors.New("boom")}
	m := send(New(closedUpdates(), f.actions(), opts...), s.msgs...)
	if s.key != 0 {
		var msgs []tea.Msg
		m, msgs = drive(m, key(s.key))
		m = send(m, msgs...)
	}
	return ansi.Strip(m.View().Content)
}

func TestScreensInEachLanguage(t *testing.T) {
	english, portuguese := languageTexts(t, "en"), languageTexts(t, "pt-BR")
	for _, screen := range languageScreens() {
		t.Run(screen.name, func(t *testing.T) {
			variants := []struct {
				name    string
				opts    []Option
				want    []string
				foreign []string
			}{
				{name: "no language", want: screen.en, foreign: portuguese},
				{name: "english", opts: []Option{WithLanguage(i18n.English)}, want: screen.en, foreign: portuguese},
				{name: "portuguese", opts: []Option{WithLanguage(i18n.BrazilianPortuguese)}, want: screen.pt, foreign: english},
			}
			for _, tt := range variants {
				t.Run(tt.name, func(t *testing.T) {
					content := screen.show(tt.opts...)
					checkTexts(t, content, tt.want, tt.foreign)
				})
			}
		})
	}
}

// checkTexts wants every text of want in content, and none of foreign.
func checkTexts(t *testing.T, content string, want, foreign []string) {
	t.Helper()
	for _, text := range want {
		if !strings.Contains(content, text) {
			t.Errorf("content = %q, want it to contain %q", content, text)
		}
	}
	for _, text := range foreign {
		if containsWords(content, text) {
			t.Errorf("content = %q, want no %q of the other language", content, text)
		}
	}
}

// containsWords reports whether text is in content without a letter right after
// it, because "j/k move" is also the start of "j/k mover".
func containsWords(content, text string) bool {
	for _, after := range strings.Split(content, text)[1:] {
		next, _ := utf8.DecodeRuneInString(after)
		if !unicode.IsLetter(next) {
			return true
		}
	}
	return false
}

// field matches a field of a text, such as {{.Width}}.
var field = regexp.MustCompile(`{{[^}]*}}`)

// languageTexts returns the texts of a language, up to their first field. It
// leaves out the only text equal in both.
func languageTexts(t *testing.T, name string) []string {
	t.Helper()
	raw, err := os.ReadFile(fmt.Sprintf("../i18n/locales/%s.json", name))
	if err != nil {
		t.Fatalf("read texts: %v", err)
	}
	var texts map[string]string
	if err := json.Unmarshal(raw, &texts); err != nil {
		t.Fatalf("decode texts: %v", err)
	}
	delete(texts, "action.volume")
	var starts []string
	for _, id := range slices.Sorted(maps.Keys(texts)) {
		if start := field.Split(texts[id], 2)[0]; strings.Trim(start, "↑↓ ") != "" {
			starts = append(starts, start)
		}
	}
	return starts
}

// TestTextsFitSmallestScreen checks that nothing is cut in the smallest
// terminal of the screen, and in the widest one of the size notice.
func TestTextsFitSmallestScreen(t *testing.T) {
	tests := []struct {
		name         string
		lang         i18n.Language
		tabs, footer string
		notice       []string
	}{
		{name: "english", lang: i18n.English,
			tabs: "[Outputs 3]   Inputs 2", footer: "j/k move · tab switch · t theme · i idiom · q quit",
			notice: []string{"Terminal too small", "Resize to at least 60×15", "Current size: 59×15", "t theme · i idiom · q quit"}},
		{name: "portuguese", lang: i18n.BrazilianPortuguese,
			tabs: "[Saídas 3]   Entradas 2", footer: "j/k mover · tab alternar · t tema · i idioma · q sair",
			notice: []string{"Terminal muito pequeno", "Aumente para pelo menos 60×15", "Tamanho atual: 59×15", "t tema · i idioma · q sair"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := send(New(noUpdates, Actions{}, WithLanguage(tt.lang)),
				colorProfile(colorprofile.TrueColor), resize(60, 15), updateMsg{Devices: twoTabDevices})

			content := m.View().Content
			lines := screenLines(content)
			if got := strings.TrimSpace(lines[tabsLine(t, content)-1]); got != tt.tabs {
				t.Errorf("tabs = %q, want %q", got, tt.tabs)
			}
			if got := strings.TrimSpace(lines[len(lines)-1]); got != tt.footer {
				t.Errorf("footer = %q, want %q", got, tt.footer)
			}

			notice := filledLines(send(m, resize(59, 15)).View().Content)
			if !slices.Equal(notice, tt.notice) {
				t.Errorf("notice = %q, want %q", notice, tt.notice)
			}
		})
	}
}

// filledLines returns the lines of content that show something, without the
// space around them.
func filledLines(content string) []string {
	var filled []string
	for _, line := range screenLines(content) {
		if text := strings.TrimSpace(line); text != "" {
			filled = append(filled, text)
		}
	}
	return filled
}

// fakeSaves records the languages asked to be saved, as "seq language", and
// fails each one with err when it is set.
type fakeSaves struct {
	calls []string
	err   error
}

func (f *fakeSaves) save(seq int, lang i18n.Language) error {
	f.calls = append(f.calls, fmt.Sprintf("%d %s", seq, lang))
	return f.err
}

// languageActions are the actions of a program where the audio changes work
// and the language is saved by f.
func languageActions(f *fakeSaves) Actions {
	actions := (&fakeVolume{}).actions()
	actions.SaveLanguage = f.save
	return actions
}

func TestLanguageKey(t *testing.T) {
	devices := updateMsg{Devices: twoTabDevices}
	tests := []struct {
		name   string
		msgs   []tea.Msg
		en, pt []string
	}{
		{name: "loading", msgs: []tea.Msg{resize(80, 24)},
			en: []string{"Loading devices…", "i idiom"}, pt: []string{"Carregando dispositivos…", "i idioma"}},
		{name: "list", msgs: []tea.Msg{resize(80, 24), devices},
			en: []string{"[Outputs 3]", "i idiom"}, pt: []string{"[Saídas 3]", "i idioma"}},
		{name: "paused", msgs: []tea.Msg{resize(80, 24), devices, updateMsg{Err: errors.New("boom")}},
			en: []string{"Updates paused", "i idiom"}, pt: []string{"Atualizações pausadas", "i idioma"}},
		{name: "failure", msgs: []tea.Msg{resize(80, 24), updateMsg{Err: errors.New("boom")}},
			en: []string{"Could not read audio devices", "i idiom"}, pt: []string{"Não foi possível ler", "i idioma"}},
		{name: "size notice", msgs: []tea.Msg{resize(59, 15)},
			en: []string{"Terminal too small", "i idiom"}, pt: []string{"Terminal muito pequeno", "i idioma"}},
	}
	english, portuguese := languageTexts(t, "en"), languageTexts(t, "pt-BR")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := send(New(noUpdates, languageActions(&fakeSaves{})), tt.msgs...)
			checkTexts(t, m.View().Content, tt.en, portuguese)
			m = send(m, key('i'))
			checkTexts(t, m.View().Content, tt.pt, english)
			m = send(m, key('i'))
			checkTexts(t, m.View().Content, tt.en, portuguese)
		})
	}
}

// TestLanguageKeepsList checks that the language changes neither the order of
// the devices nor the selection of each tab.
func TestLanguageKeepsList(t *testing.T) {
	devices := []audio.Device{output("Zeta", true), output("Áudio", false), input("Mic B", false), input("Mic A", true)}
	m := send(New(noUpdates, languageActions(&fakeSaves{})), append(session(devices...), key('j'), key('i'))...)

	content := m.View().Content
	if got := selectedName(content); got != "Áudio" {
		t.Errorf("selected output = %q, want %q", got, "Áudio")
	}
	if strings.Index(content, "Zeta") > strings.Index(content, "Áudio") {
		t.Errorf("content = %q, want the devices in the order received", content)
	}
	if got := selectedName(send(m, tabKey).View().Content); got != "Mic A" {
		t.Errorf("selected input = %q, want %q", got, "Mic A")
	}
}

func TestLanguageSave(t *testing.T) {
	f := &fakeSaves{}
	m := send(New(noUpdates, languageActions(f)), session(output("Speakers", true))...)

	m, saved := drive(m, key('i'))
	before := m.View().Content
	m = send(m, saved...)
	if after := m.View().Content; after != before {
		t.Errorf("content after the save = %q, want no change from %q", after, before)
	}
	m, _ = drive(m, key('m'))
	drive(m, key('i'))

	// The mute between them takes number 2.
	if want := []string{"1 pt-BR", "3 en"}; !slices.Equal(f.calls, want) {
		t.Errorf("saves = %q, want %q", f.calls, want)
	}
}

func TestLanguageSaveFailure(t *testing.T) {
	const notice = "Falha ao salvar o idioma: boom"
	tests := []struct {
		name string
		// keys are pressed before the answer to the first key arrives, and
		// later after it.
		keys, later string
		want        string
	}{
		{name: "failure is shown", keys: "i", want: " Knob  " + notice},
		{name: "next key clears it", keys: "i", later: "j", want: " Knob"},
		{name: "audio key before the answer", keys: "il", want: " Knob  " + notice},
		{name: "answer to an older save is ignored", keys: "iii", want: " Knob"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeSaves{err: errors.New("boom")}
			m := send(New(noUpdates, languageActions(f)), session(output("Speakers", true))...)
			m, answer := drive(m, key(rune(tt.keys[0])))
			for _, code := range tt.keys[1:] {
				m = send(m, key(code))
			}
			m = send(m, answer...)
			for _, code := range tt.later {
				m = send(m, key(code))
			}

			content := m.View().Content
			if got := screenLines(content)[0]; got != tt.want {
				t.Errorf("first row = %q, want %q", got, tt.want)
			}
			if !strings.Contains(content, "[Saídas 1]") {
				t.Errorf("content = %q, want the new language", content)
			}
		})
	}
}

func TestSettingsErrorNotice(t *testing.T) {
	cause := errors.New("permission denied: /home/someone/.config/knob/config.json")
	paused := []tea.Msg{resize(80, 24), updateMsg{Devices: twoTabDevices}, updateMsg{Err: errors.New("lost")}}
	tests := []struct {
		name string
		lang i18n.Language
		msgs []tea.Msg
		want string
	}{
		{name: "shown at the start", lang: i18n.English, msgs: []tea.Msg{resize(100, 24)},
			want: " Knob  Could not read settings: permission denied: /home/someone/.config/knob/config.json"},
		{name: "reason fits 60 columns", lang: i18n.BrazilianPortuguese, msgs: []tea.Msg{resize(60, 15)},
			want: " Knob  Falha ao ler a configuração: permission denied: /hom…"},
		{name: "next key clears it", lang: i18n.English, msgs: []tea.Msg{resize(80, 24), key('j')}, want: " Knob"},
		{name: "pause comes first", lang: i18n.English, msgs: paused, want: " Knob  Updates paused · reconnecting…"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := send(New(noUpdates, Actions{}, WithLanguage(tt.lang), WithSettingsErr(cause)), tt.msgs...)
			if got := screenLines(m.View().Content)[0]; got != tt.want {
				t.Errorf("first row = %q, want %q", got, tt.want)
			}
		})
	}
	t.Run("no error shows nothing", func(t *testing.T) {
		m := send(New(noUpdates, Actions{}, WithSettingsErr(nil)), resize(80, 24))
		if got := screenLines(m.View().Content)[0]; got != " Knob" {
			t.Errorf("first row = %q, want only the name", got)
		}
	})
}

func TestUnsavedLanguage(t *testing.T) {
	const en, pt = i18n.English, i18n.BrazilianPortuguese
	tests := []struct {
		name string
		// presses is the number of times i is pressed, and answers how many of
		// the first saves have an answer, which is err.
		presses, answers int
		err              error
		wantSeq          int
		wantLang         i18n.Language
		wantOK           bool
	}{
		{name: "no choice"},
		{name: "no answer", presses: 1, wantSeq: 1, wantLang: pt, wantOK: true},
		{name: "saved", presses: 1, answers: 1},
		{name: "failed", presses: 1, answers: 1, err: errors.New("boom")},
		{name: "last one without an answer", presses: 2, answers: 1, wantSeq: 2, wantLang: en, wantOK: true},
		{name: "all saved", presses: 2, answers: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(noUpdates, languageActions(&fakeSaves{err: tt.err}))
			var saves []tea.Msg
			for range tt.presses {
				var msgs []tea.Msg
				m, msgs = drive(m, key('i'))
				saves = append(saves, msgs...)
			}
			m = send(m, saves[:tt.answers]...)

			seq, lang, ok := UnsavedLanguage(m)
			if seq != tt.wantSeq || lang != tt.wantLang || ok != tt.wantOK {
				t.Errorf("UnsavedLanguage() = %d, %q, %t, want %d, %q, %t", seq, lang, ok, tt.wantSeq, tt.wantLang, tt.wantOK)
			}
		})
	}
}
