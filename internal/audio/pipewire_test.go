package audio

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
