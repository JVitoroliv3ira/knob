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

// loadFunc queries the audio devices. It must return once ctx is canceled.
type loadFunc func(context.Context) ([]audio.Device, error)

// run starts the interface and returns the process exit code. Failures go to
// stderr instead of a panic, so the user sees the cause. The context given to
// load is canceled when run returns, so a query still running ends with the
// program.
func run(stderr io.Writer, load loadFunc, opts ...tea.ProgramOption) int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	query := func() ([]audio.Device, error) { return load(ctx) }
	program := tea.NewProgram(tui.New(query), opts...)
	if _, err := program.Run(); err != nil {
		// A failed write to stderr has nowhere left to be reported; the exit
		// code 1 still signals the failure.
		_, _ = fmt.Fprintf(stderr, "knob: %v\n", err)
		return 1
	}
	return 0
}

// listDevices reads the devices of the running audio session. The zero
// language.Tag sorts names in Brazilian Portuguese.
func listDevices(ctx context.Context) ([]audio.Device, error) {
	return audio.ListDevices(ctx, language.Tag{})
}

func main() {
	os.Exit(run(os.Stderr, listDevices))
}
