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

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// runTimeout bounds each run, so a broken quit path fails the test instead of
// hanging it.
const runTimeout = 5 * time.Second

// noDevices is a query that answers at once with no devices. Tests here never
// reach the audio system.
func noDevices(context.Context) ([]audio.Device, error) { return nil, nil }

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
			code := run(&stderr, noDevices,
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
	code := run(&stderr, noDevices,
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

// TestRunCancelsLoad checks that a query still running when the program quits
// is released: run cancels its context on return, and the query returns.
func TestRunCancelsLoad(t *testing.T) {
	started := make(chan struct{})
	released := make(chan struct{})
	load := func(ctx context.Context) ([]audio.Device, error) {
		close(started)
		<-ctx.Done()
		close(released)
		return nil, ctx.Err()
	}

	ctx, cancel := context.WithTimeout(t.Context(), runTimeout)
	defer cancel()

	input, send := io.Pipe()
	defer func() { _ = send.Close() }()
	// q is sent only once the query runs, so the query is in flight when the
	// program quits.
	go func() {
		<-started
		_, _ = send.Write([]byte("q"))
	}()

	var stderr bytes.Buffer
	if code := run(&stderr, load,
		tea.WithContext(ctx),
		tea.WithInput(input),
		tea.WithOutput(io.Discard),
	); code != 0 {
		t.Fatalf("run() = %d, want 0; stderr %q", code, stderr.String())
	}

	select {
	case <-released:
	case <-ctx.Done():
		t.Fatal("query was not released after q quit the program")
	}
}
