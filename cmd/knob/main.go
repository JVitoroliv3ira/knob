package main

import (
	"fmt"
	"io"
	"os"

	"github.com/JVitoroliv3ira/knob/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func run(stderr io.Writer, opts ...tea.ProgramOption) int {
	if _, err := tea.NewProgram(tui.New(), opts...).Run(); err != nil {
		fmt.Fprintf(stderr, "knob: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Stderr))
}
