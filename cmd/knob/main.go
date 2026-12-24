package main

import (
	"context"
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/text/language"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
	"github.com/JVitoroliv3ira/knob/internal/tui"
)

// watchFunc starts watching the audio devices. Its channel closes after ctx is
// canceled and the watch has stopped.
type watchFunc func(context.Context) <-chan audio.Update

// audioSystem is the audio layer the program depends on. Tests replace its
// parts, so they never reach the real audio.
type audioSystem struct {
	watch        watchFunc
	changeVolume func(ctx context.Context, id string, delta int) error
	setMuted     func(ctx context.Context, id string, muted bool) error
	setDefault   func(ctx context.Context, id string) error
}

// run starts the interface and returns the process exit code. Failures go to
// stderr instead of a panic, so the user sees the cause. When the interface
// ends, the watch is canceled and run waits for it to stop. Then it waits for
// the changes in progress, which end or expire on their own, so no audio
// process outlives the program. A change does not share the watch's context,
// because the watch stops first and the change must still finish. The choice of
// language is saved last, when Bubble Tea ended before saving it.
func run(stderr io.Writer, system audioSystem, prefs settings, opts ...tea.ProgramOption) int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	updates := system.watch(ctx)
	var running changes
	actions := tui.Actions{
		ChangeVolume: func(id string, delta int) error {
			return running.do(func() error {
				return system.changeVolume(context.Background(), id, delta)
			})
		},
		SetMuted: func(id string, muted bool) error {
			return running.do(func() error {
				return system.setMuted(context.Background(), id, muted)
			})
		},
		SetDefault: func(id string) error {
			return running.do(func() error {
				return system.setDefault(context.Background(), id)
			})
		},
		SaveLanguage: func(seq int, lang i18n.Language) error {
			return running.do(func() error { return prefs.save(seq, lang) })
		},
	}
	first := tui.New(updates, actions, tui.WithLanguage(prefs.lang), tui.WithSettingsErr(prefs.err))
	final, err := tea.NewProgram(first, opts...).Run()

	cancel()
	for range updates {
		// Reading until the channel closes is what waits for the watch to stop.
	}
	running.close()
	savePending(stderr, final, prefs.save)
	if err != nil {
		// A failed write to stderr has nowhere left to be reported; the exit
		// code 1 still signals the failure.
		_, _ = fmt.Fprintf(stderr, "knob: %v\n", err)
		return 1
	}
	return 0
}

// watchDevices watches the audio devices. The zero language.Tag sorts names in
// Brazilian Portuguese.
func watchDevices(ctx context.Context) <-chan audio.Update {
	return audio.Watch(ctx, language.Tag{})
}

func main() {
	os.Exit(run(os.Stderr, audioSystem{
		watch:        watchDevices,
		changeVolume: audio.ChangeVolume,
		setMuted:     audio.SetMuted,
		setDefault:   audio.SetDefault,
	}, startupSettings(os.UserConfigDir, os.Getenv)))
}
