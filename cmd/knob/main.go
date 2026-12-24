package main

import (
	"context"
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/text/language"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/tui"
)

// watchFunc starts watching the audio devices. Its channel closes after ctx is
// canceled and the watch has stopped.
type watchFunc func(context.Context) <-chan audio.Update

// run starts the interface and returns the process exit code. Failures go to
// stderr instead of a panic, so the user sees the cause. When the interface
// ends, the watch is canceled and run waits for it to stop, so no audio query
// outlives the program.
func run(stderr io.Writer, watch watchFunc, opts ...tea.ProgramOption) int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	updates := watch(ctx)
	program := tea.NewProgram(tui.New(updates), opts...)
	_, err := program.Run()

	cancel()
	for range updates {
		// Reading until the channel closes is what waits for the watch to stop.
	}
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
	os.Exit(run(os.Stderr, watchDevices))
}
