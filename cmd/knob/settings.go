package main

import (
	"fmt"
	"io"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/JVitoroliv3ira/knob/internal/config"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
	"github.com/JVitoroliv3ira/knob/internal/tui"
)

// settings is what the program knows about the language when it starts. Tests
// build their own, so they never reach the file of the user.
type settings struct {
	lang i18n.Language
	err  error // why the saved choice could not be read, or nil
	save func(seq int, lang i18n.Language) error
}

// startupSettings reads the saved choice from the directory configDir gives.
// Without a choice it can use, the language is the one of the environment.
func startupSettings(configDir func() (string, error), getenv func(string) string) settings {
	system := i18n.FromEnv(getenv)
	dir, err := configDir()
	if err != nil {
		return settings{lang: system, err: err, save: func(int, i18n.Language) error { return err }}
	}

	path := filepath.Join(dir, "knob", "config.json")
	store := config.NewStore(path)
	start := settings{lang: system, save: func(seq int, lang i18n.Language) error {
		return store.Save(seq, config.Settings{Language: lang})
	}}
	saved, err := config.Load(path)
	start.err = err
	if saved.Language != "" {
		start.lang = saved.Language
	}
	return start
}

// savePending saves the choice that final, the model of the finished program,
// still has without an answer. The screen is gone, so a failure goes to stderr.
func savePending(stderr io.Writer, final tea.Model, save func(int, i18n.Language) error) {
	seq, lang, ok := tui.UnsavedLanguage(final)
	if !ok {
		return
	}
	if err := save(seq, lang); err != nil {
		// A failed write to stderr has nowhere left to be reported.
		_, _ = fmt.Fprintf(stderr, "knob: save language: %v\n", err)
	}
}
