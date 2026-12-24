package audio

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRunControl(t *testing.T) {
	tests := []struct {
		name     string
		script   string
		timeout  time.Duration
		cancel   bool
		wantErr  error
		wantText string
	}{
		{name: "exits with status 0", script: "exit 0", timeout: controlTimeout},
		{name: "refused with stderr", script: "echo 'No such entity' >&2; exit 1", timeout: controlTimeout, wantErr: ErrRefused, wantText: "No such entity"},
		{name: "refused without stderr", script: "exit 1", timeout: controlTimeout, wantErr: ErrRefused, wantText: "exit status 1"},
		{name: "zero timeout", script: "exec sleep 60", timeout: 0, wantErr: ErrTimeout},
		{name: "canceled context", script: "exit 0", timeout: controlTimeout, cancel: true, wantErr: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command := writeScript(t, tt.script)
			err := runControl(commandContext(t, tt.cancel), tt.timeout, command)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("runControl() error = %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("runControl() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantText != "" && !strings.Contains(err.Error(), tt.wantText) {
				t.Errorf("error %q does not contain %q", err, tt.wantText)
			}
		})
	}
}

// TestRunControlStops checks that canceling the context stops the change
// itself, so no process is left running after runControl returns.
func TestRunControlStops(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	command := writeScript(t, fmt.Sprintf(`echo $$ > %s; exec sleep 60`, pidFile))

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runControl(ctx, controlTimeout, command) }()

	pid := readPID(t, pidFile)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("runControl() error = %v, want context.Canceled", err)
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Errorf("process %d still exists after runControl returned: %v", pid, err)
	}
}

// readPID waits until a fake tool has written its process ID to pidFile.
func readPID(t *testing.T, pidFile string) int {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, err := os.ReadFile(pidFile)
		if err == nil {
			var pid int
			if _, err := fmt.Sscan(string(data), &pid); err == nil {
				return pid
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("fake tool did not write its pid to %s", pidFile)
		}
		time.Sleep(time.Millisecond)
	}
}
