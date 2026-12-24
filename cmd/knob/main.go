package main

import (
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/JVitoroliv3ira/knob/internal/tui"
)

// run starts the interface and returns the process exit code. Failures go to
// stderr instead of a panic, so the user sees the cause.
func run(stderr io.Writer, opts ...tea.ProgramOption) int {
	program := tea.NewProgram(tui.New(), opts...)
	if _, err := program.Run(); err != nil {
		// A failed write to stderr has nowhere left to be reported; the exit
		// code 1 still signals the failure.
		_, _ = fmt.Fprintf(stderr, "knob: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Stderr))
}
