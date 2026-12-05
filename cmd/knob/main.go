package main

import (
	"context"
	"fmt"
	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"io"
	"os"
)

func run(stderr io.Writer, discover tui.DiscoverFunc, opts ...tea.ProgramOption) int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, err := tea.NewProgram(tui.New(ctx, discover), opts...).Run(); err != nil {
		fmt.Fprintf(stderr, "knob: %v\n", err)
		return 1
	}
	return 0
}
func main() { os.Exit(run(os.Stderr, audio.Discover)) }
