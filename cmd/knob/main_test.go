package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// runTimeout bounds each run, so a broken quit path fails the test instead of
// hanging it.
const runTimeout = 5 * time.Second

func TestRunQuits(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "q quits", input: "q"},
		{name: "ctrl+c quits", input: "\x03"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), runTimeout)
			defer cancel()

			var stderr bytes.Buffer
			code := run(&stderr,
				tea.WithContext(ctx),
				tea.WithInput(strings.NewReader(tt.input)),
				tea.WithOutput(io.Discard),
			)

			if code != 0 {
				t.Errorf("run() = %d, want 0", code)
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}

// failingReader simulates input that is lost while the program is running.
type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("input lost")
}

func TestRunReportsFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), runTimeout)
	defer cancel()

	var stderr bytes.Buffer
	code := run(&stderr,
		tea.WithContext(ctx),
		tea.WithInput(failingReader{}),
		tea.WithOutput(io.Discard),
	)

	if code != 1 {
		t.Errorf("run() = %d, want 1", code)
	}
	if !strings.HasPrefix(stderr.String(), "knob: ") {
		t.Errorf("stderr = %q, want prefix %q", stderr.String(), "knob: ")
	}
	if !strings.Contains(stderr.String(), "input lost") {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), "input lost")
	}
}
