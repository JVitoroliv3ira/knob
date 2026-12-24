package audio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// writeScript creates an executable fake tool with the given shell body.
func writeScript(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake-tool")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatalf("write fake tool: %v", err)
	}
	return path
}

// commandPath returns the script written for a row, or the row's command when
// it has no script.
func commandPath(t *testing.T, command, script string) string {
	t.Helper()
	if script != "" {
		return writeScript(t, script)
	}
	return command
}

// commandContext returns the test context, cancelled when the row asks for it.
func commandContext(t *testing.T, cancelled bool) context.Context {
	t.Helper()
	ctx := t.Context()
	if !cancelled {
		return ctx
	}
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	return ctx
}

func TestRunCommand(t *testing.T) {
	tests := []struct {
		name      string
		script    string
		command   string
		cancelled bool
		wantOut   string
		wantErr   error
		wantText  string
	}{
		{name: "prints standard output", script: `printf ok`, wantOut: "ok"},
		{
			name:     "reports the service error with its stderr",
			script:   `echo "can't connect" >&2; exit 255`,
			wantErr:  ErrServiceUnavailable,
			wantText: "can't connect",
		},
		{
			name:     "reports a missing tool with its name",
			command:  "knob-missing-tool",
			wantErr:  ErrToolNotFound,
			wantText: "knob-missing-tool",
		},
		{
			name:      "returns cancellation before running",
			script:    `printf ok`,
			cancelled: true,
			wantErr:   context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := commandContext(t, tt.cancelled)
			out, err := runCommand(ctx, commandPath(t, tt.command, tt.script))
			checkRunCommand(t, out, err, tt.wantOut, tt.wantErr, tt.wantText)
		})
	}
}

// checkRunCommand asserts either the expected output, or the expected error
// with no output and a message that contains wantText.
func checkRunCommand(t *testing.T, out []byte, err error, wantOut string, wantErr error, wantText string) {
	t.Helper()
	if wantErr != nil {
		if !errors.Is(err, wantErr) {
			t.Fatalf("error = %v, want %v", err, wantErr)
		}
		if !strings.Contains(err.Error(), wantText) {
			t.Fatalf("error = %q, want it to contain %q", err, wantText)
		}
		if out != nil {
			t.Fatalf("output = %q, want nil on failure", out)
		}
		return
	}
	if err != nil {
		t.Fatalf("runCommand() error = %v", err)
	}
	if string(out) != wantOut {
		t.Fatalf("output = %q, want %q", out, wantOut)
	}
}

// collectBatches runs stream and returns the batches it sends, with its error.
// Each batch is compacted, so the spacing of the fake output does not matter.
func collectBatches(stream func(chan<- []byte) error) ([]string, error) {
	batches := make(chan []byte)
	done := make(chan error, 1)
	go func() { done <- stream(batches) }()

	var got []string
	for {
		select {
		case batch := <-batches:
			var compact bytes.Buffer
			_ = json.Compact(&compact, batch)
			got = append(got, compact.String())
		case err := <-done:
			return got, err
		}
	}
}

// TestStreamCommand checks the batches read from a command's output and the
// error of each way the stream can end.
func TestStreamCommand(t *testing.T) {
	tests := []struct {
		name        string
		script      string
		command     string
		cancelled   bool
		wantBatches []string
		wantErr     error
		wantText    string
	}{
		{
			name:        "batches followed by status 0 is an error",
			script:      `echo '[1]'; echo '[2,3]'; exit 0`,
			wantBatches: []string{"[1]", "[2,3]"},
			wantErr:     ErrServiceUnavailable,
		},
		{
			name:        "array over several lines is one batch",
			script:      `printf '[\n1,\n2]\n'`,
			wantBatches: []string{"[1,2]"},
			wantErr:     ErrServiceUnavailable,
		},
		{
			name:     "stderr and status 255 keeps the cause",
			script:   `echo "can't connect" >&2; exit 255`,
			wantErr:  ErrServiceUnavailable,
			wantText: "can't connect",
		},
		{
			name:        "invalid text after a batch is an invalid response",
			script:      `echo '[1]'; echo x`,
			wantBatches: []string{"[1]"},
			wantErr:     ErrInvalidResponse,
		},
		{
			name:     "missing command names the tool",
			command:  "knob-no-such-command",
			wantErr:  ErrToolNotFound,
			wantText: "knob-no-such-command",
		},
		{
			name:      "cancelled context returns at once",
			script:    `echo '[1]'`,
			cancelled: true,
			wantErr:   context.Canceled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := commandContext(t, tt.cancelled)
			command := commandPath(t, tt.command, tt.script)
			batches, err := collectBatches(func(ch chan<- []byte) error {
				return streamCommand(ctx, ch, command)
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("streamCommand() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantText != "" && !strings.Contains(err.Error(), tt.wantText) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantText)
			}
			if strings.Join(batches, " ") != strings.Join(tt.wantBatches, " ") {
				t.Errorf("batches = %v, want %v", batches, tt.wantBatches)
			}
		})
	}
}

// TestStreamCommandStops checks that canceling the context stops the command
// itself, so no process is left running after streamCommand returns.
func TestStreamCommandStops(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	script := fmt.Sprintf(`echo $$ > %s; echo '[1]'; printf '[2'; exec sleep 60`, pidFile)
	command := writeScript(t, script)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	batches := make(chan []byte)
	done := make(chan error, 1)
	go func() { done <- streamCommand(ctx, batches, command) }()

	<-batches
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("streamCommand() error = %v, want context.Canceled", err)
	}

	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read pid: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatalf("parse pid: %v", err)
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Errorf("process %d still exists after streamCommand returned: %v", pid, err)
	}
}

// TestStreamCommandStopsWhileBlocked checks that a stream nobody reads still
// stops when its context is canceled.
func TestStreamCommandStopsWhileBlocked(t *testing.T) {
	sentinel := filepath.Join(t.TempDir(), "written")
	command := writeScript(t, fmt.Sprintf(`echo '[1]'; touch %s; exec sleep 60`, sentinel))

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- streamCommand(ctx, make(chan []byte), command) }()

	// The command has written its batch once the sentinel exists. Nothing reads
	// the channel, so streamCommand is blocked sending it.
	for {
		if _, err := os.Stat(sentinel); err == nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("streamCommand() error = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("streamCommand() did not return after cancel")
	}
}
