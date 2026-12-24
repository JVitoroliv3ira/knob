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
			command := tt.command
			if tt.script != "" {
				command = writeScript(t, tt.script)
			}
			ctx := t.Context()
			if tt.cancelled {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			out, err := runCommand(ctx, command)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantText) {
					t.Fatalf("error = %q, want it to contain %q", err, tt.wantText)
				}
				if out != nil {
					t.Fatalf("output = %q, want nil on failure", out)
				}
				return
			}
			if err != nil {
				t.Fatalf("runCommand() error = %v", err)
			}
			if string(out) != tt.wantOut {
				t.Fatalf("output = %q, want %q", out, tt.wantOut)
			}
		})
	}
}
