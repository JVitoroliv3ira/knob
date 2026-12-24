package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
	"github.com/JVitoroliv3ira/knob/internal/tui"
)

// env returns a fake environment with only LANG set.
func env(lang string) func(string) string {
	return func(name string) string {
		if name == "LANG" {
			return lang
		}
		return ""
	}
}

func inDir(dir string) func() (string, error) {
	return func() (string, error) { return dir, nil }
}

func TestStartupSettings(t *testing.T) {
	tests := []struct {
		name string
		// content is the saved file. An empty one is not created.
		content string
		lang    string
		want    i18n.Language
		wantErr string // "<nil>" for no error
	}{
		{name: "saved choice wins", content: `{"language":"pt-BR"}`, lang: "en_US.UTF-8", want: i18n.BrazilianPortuguese, wantErr: "<nil>"},
		{name: "saved english wins", content: `{"language":"en"}`, lang: "pt_BR.UTF-8", want: i18n.English, wantErr: "<nil>"},
		{name: "no file uses the system", lang: "pt_BR.UTF-8", want: i18n.BrazilianPortuguese, wantErr: "<nil>"},
		{name: "no choice uses the system", content: `{"theme":"dark"}`, lang: "pt_BR.UTF-8", want: i18n.BrazilianPortuguese, wantErr: "<nil>"},
		{name: "invalid file uses the system", content: `{`, lang: "pt_BR.UTF-8", want: i18n.BrazilianPortuguese, wantErr: "not a JSON object"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.content != "" {
				writeSettings(t, dir, tt.content)
			}

			got := startupSettings(inDir(dir), env(tt.lang))

			if got.lang != tt.want {
				t.Errorf("lang = %q, want %q", got.lang, tt.want)
			}
			if msg := fmt.Sprint(got.err); !strings.Contains(msg, tt.wantErr) {
				t.Errorf("err = %q, want %q", msg, tt.wantErr)
			}
		})
	}
}

// TestStartupCreatesNothing checks that opening the program leaves no file
// behind when the user has not chosen a language.
func TestStartupCreatesNothing(t *testing.T) {
	dir := t.TempDir()
	startupSettings(inDir(dir), env("pt_BR.UTF-8"))
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read directory: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %v, want none", entries)
	}
}

func writeSettings(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(dir, "knob"), 0o700); err != nil {
		t.Fatalf("create directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "knob", "config.json"), []byte(content), 0o600); err != nil {
		t.Fatalf("write settings: %v", err)
	}
}

// TestStartupSettingsWithoutDirectory checks a system that does not say where
// the settings are. The program still starts, and both notices give the cause.
func TestStartupSettingsWithoutDirectory(t *testing.T) {
	cause := errors.New("$HOME is not defined")

	got := startupSettings(func() (string, error) { return "", cause }, env("pt_BR.UTF-8"))

	if got.lang != i18n.BrazilianPortuguese {
		t.Errorf("lang = %q, want the one of the system", got.lang)
	}
	if !errors.Is(got.err, cause) {
		t.Errorf("err = %v, want %v", got.err, cause)
	}
	if err := got.save(1, i18n.English); !errors.Is(err, cause) {
		t.Errorf("save() = %v, want %v", err, cause)
	}
}

func TestSettingsSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	first := startupSettings(inDir(dir), env("en_US.UTF-8"))
	if err := first.save(1, i18n.BrazilianPortuguese); err != nil {
		t.Fatalf("save() = %v", err)
	}

	second := startupSettings(inDir(dir), env("en_US.UTF-8"))

	if second.lang != i18n.BrazilianPortuguese || second.err != nil {
		t.Errorf("after a restart = %q, %v, want %q", second.lang, second.err, i18n.BrazilianPortuguese)
	}
}

// recordedSaves keeps the language of each choice, by its number. The commands
// run at the same time, so the order of the calls says nothing.
type recordedSaves struct {
	mu    sync.Mutex
	bySeq map[int]i18n.Language
}

func (r *recordedSaves) save(seq int, lang i18n.Language) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.bySeq == nil {
		r.bySeq = map[int]i18n.Language{}
	}
	r.bySeq[seq] = lang
	return nil
}

func TestRunLanguage(t *testing.T) {
	tests := []struct {
		name  string
		start i18n.Language
		input string
		// last is the number of the last choice, or zero for none.
		last int
		want i18n.Language
	}{
		{name: "from portuguese", start: i18n.BrazilianPortuguese, input: "iq", last: 1, want: i18n.English},
		{name: "from the zero value", input: "iq", last: 1, want: i18n.BrazilianPortuguese},
		{name: "fast presses", input: "iiiq", last: 3, want: i18n.BrazilianPortuguese},
		{name: "no choice saves nothing", start: i18n.BrazilianPortuguese, input: "q"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), runTimeout)
			defer cancel()

			var saves recordedSaves
			code := run(io.Discard, audioSystem{watch: noUpdates}, settings{lang: tt.start, save: saves.save},
				tea.WithContext(ctx),
				tea.WithInput(strings.NewReader(tt.input)),
				tea.WithOutput(io.Discard),
			)

			if code != 0 {
				t.Errorf("run() = %d, want 0", code)
			}
			if tt.last == 0 && len(saves.bySeq) != 0 {
				t.Errorf("saves = %v, want none", saves.bySeq)
			}
			if got := saves.bySeq[tt.last]; got != tt.want {
				t.Errorf("choice %d = %q, want %q", tt.last, got, tt.want)
			}
		})
	}
}

// TestRunSavesWithoutAnswer checks a program that ends while the choice is still
// being saved. The answer does not reach the interface, so run saves the choice
// again: it cannot know that the first save worked.
func TestRunSavesWithoutAnswer(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), runTimeout)
	defer cancel()

	started, watchStopped := make(chan struct{}), make(chan struct{})
	watch := func(ctx context.Context) <-chan audio.Update {
		updates := make(chan audio.Update)
		go func() {
			<-ctx.Done()
			close(watchStopped)
			close(updates)
		}()
		return updates
	}
	var calls []string
	save := func(seq int, lang i18n.Language) error {
		calls = append(calls, fmt.Sprintf("%d %s", seq, lang))
		if len(calls) == 1 {
			close(started)
			// run stops the watch only after the interface has ended.
			<-watchStopped
		}
		return nil
	}

	input, writer := io.Pipe()
	defer func() { _ = writer.Close() }()
	go func() {
		_, _ = writer.Write([]byte("i"))
		<-started
		_, _ = writer.Write([]byte("q"))
	}()
	run(io.Discard, audioSystem{watch: watch}, settings{save: save},
		tea.WithContext(ctx),
		tea.WithInput(input),
		tea.WithOutput(io.Discard),
	)

	if want := []string{"1 pt-BR", "1 pt-BR"}; !slices.Equal(calls, want) {
		t.Errorf("saves = %q, want %q", calls, want)
	}
}

func TestSavePending(t *testing.T) {
	press := tea.KeyPressMsg{Code: 'i', Text: "i"}
	tests := []struct {
		name       string
		pressed    bool
		err        error
		want       map[int]i18n.Language
		wantStderr string
	}{
		{name: "nothing pending"},
		{name: "pending choice is saved", pressed: true, want: map[int]i18n.Language{1: i18n.BrazilianPortuguese}},
		{name: "failure goes to stderr", pressed: true, err: errors.New("boom"), wantStderr: "knob: save language: boom\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The command of the key is never run, as when q comes right after.
			final := tui.New(make(chan audio.Update), tui.Actions{})
			if tt.pressed {
				final, _ = final.Update(press)
			}
			var saves recordedSaves
			save := saves.save
			if tt.err != nil {
				save = func(int, i18n.Language) error { return tt.err }
			}

			var stderr bytes.Buffer
			savePending(&stderr, final, save)

			if len(saves.bySeq) != len(tt.want) || saves.bySeq[1] != tt.want[1] {
				t.Errorf("saves = %v, want %v", saves.bySeq, tt.want)
			}
			if stderr.String() != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}
