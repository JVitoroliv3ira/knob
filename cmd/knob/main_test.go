package main

import (
	"bytes"
	"context"
	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"time"
)

func TestRunRestoresTerminalOnQuit(t *testing.T) {
	for _, test := range []struct{ name, input string }{{"q", "q"}, {"Ctrl+C", "\x03"}} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			var stderr, output bytes.Buffer
			status := run(&stderr, func(context.Context) (audio.Snapshot, error) { return audio.Snapshot{}, nil }, tea.WithContext(ctx), tea.WithInput(strings.NewReader(test.input)), tea.WithOutput(&output), tea.WithoutSignalHandler())
			out := output.String()
			if status != 0 || stderr.Len() != 0 || !strings.Contains(out, "Knob") {
				t.Fatalf("status=%d stderr=%q output=%q", status, stderr.String(), out)
			}
			enter := strings.Index(out, ansi.SetAltScreenSaveCursorMode)
			exit := strings.Index(out, ansi.ResetAltScreenSaveCursorMode)
			if enter < 0 || exit <= enter {
				t.Fatalf("terminal alternate-screen restore sequences missing or out of order: %q", out)
			}
		})
	}
}

var _ tui.DiscoverFunc
