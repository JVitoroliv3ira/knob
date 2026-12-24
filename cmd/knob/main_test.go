package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// runTimeout bounds each run, so a broken quit path fails the test instead of
// hanging it.
const runTimeout = 5 * time.Second

// noUpdates is a watch that stops at once, with no updates. Tests here never
// reach the audio system.
func noUpdates(context.Context) <-chan audio.Update {
	updates := make(chan audio.Update)
	close(updates)
	return updates
}

// watchUntilCanceled is a watch that stops when its context is canceled. It
// reports the stop through stopped, which is set before the channel closes.
func watchUntilCanceled(stopped *atomic.Bool) watchFunc {
	return func(ctx context.Context) <-chan audio.Update {
		updates := make(chan audio.Update)
		go func() {
			<-ctx.Done()
			stopped.Store(true)
			close(updates)
		}()
		return updates
	}
}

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
			code := run(&stderr, audioSystem{watch: noUpdates}, settings{},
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
	code := run(&stderr, audioSystem{watch: noUpdates}, settings{},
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

// TestRunWaitsForWatch checks that run returns only after the watch has
// stopped, whatever ends the program: q, Ctrl+C or a failed input.
func TestRunWaitsForWatch(t *testing.T) {
	tests := []struct {
		name  string
		input io.Reader
	}{
		{name: "q quits", input: strings.NewReader("q")},
		{name: "ctrl+c quits", input: strings.NewReader("\x03")},
		{name: "failed input quits", input: failingReader{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), runTimeout)
			defer cancel()

			var stopped atomic.Bool
			var stderr bytes.Buffer
			run(&stderr, audioSystem{watch: watchUntilCanceled(&stopped)}, settings{},
				tea.WithContext(ctx),
				tea.WithInput(tt.input),
				tea.WithOutput(io.Discard),
			)

			if !stopped.Load() {
				t.Error("run() returned before the watch stopped")
			}
		})
	}
}

// TestRunWaitsForChange checks that run returns only after a change in progress
// has ended. The change ends when the watch stops, so run must cancel the watch
// before it waits for the change.
func TestRunWaitsForChange(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), runTimeout)
	defer cancel()

	volume, isDefault, muted := 50, true, false
	speakers := audio.Device{
		ID: "output:spk", Name: "Speakers", Direction: audio.Output,
		Volume: &volume, Default: &isDefault, Muted: &muted,
	}
	list := audio.Update{Devices: []audio.Device{speakers}}
	sized := make(chan struct{})
	sizedOnce := sync.OnceFunc(func() { close(sized) })
	listed := make(chan struct{})
	started := make(chan struct{})
	watchStopped := make(chan struct{})
	var changeEnded atomic.Bool
	var startOnce sync.Once

	watch := func(ctx context.Context) <-chan audio.Update {
		updates := make(chan audio.Update)
		go func() {
			// The second send is accepted only once the first list has been
			// handled, so the device is shown before the key is pressed.
			updates <- list
			updates <- list
			close(listed)
			<-ctx.Done()
			close(watchStopped)
			close(updates)
		}()
		return updates
	}
	changeVolume := func(_ context.Context, _ string, _ int) error {
		startOnce.Do(func() { close(started) })
		<-watchStopped
		changeEnded.Store(true)
		return nil
	}

	input, writer := io.Pipe()
	defer func() { _ = writer.Close() }()
	var code int
	done := make(chan struct{})
	go func() {
		defer close(done)
		code = run(io.Discard, audioSystem{watch: watch, changeVolume: changeVolume}, settings{},
			tea.WithContext(ctx),
			tea.WithInput(input),
			tea.WithOutput(io.Discard),
			tea.WithWindowSize(80, 24),
			tea.WithFilter(func(m tea.Model, msg tea.Msg) tea.Msg {
				if _, ok := msg.(tea.WindowSizeMsg); ok {
					sizedOnce()
				}
				return msg
			}),
		)
	}()

	<-sized
	<-listed
	if _, err := writer.Write([]byte("l")); err != nil {
		t.Fatalf("write key: %v", err)
	}
	<-started
	if _, err := writer.Write([]byte("q")); err != nil {
		t.Fatalf("write quit: %v", err)
	}
	<-done

	if code != 0 {
		t.Errorf("run() = %d, want 0", code)
	}
	if !changeEnded.Load() {
		t.Error("run() returned before the change ended")
	}
}
