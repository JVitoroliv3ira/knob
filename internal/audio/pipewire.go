package audio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// waitDelay bounds the wait for the output pipes after the command is killed.
// A child process that keeps them open would otherwise hang the query.
const waitDelay = time.Second

// dumpPipeWire returns the object dump of the running PipeWire session. It is
// read-only and lists the names, volumes, mute state and defaults of every node.
func dumpPipeWire(ctx context.Context) ([]byte, error) {
	return runCommand(ctx, "pw-dump", "--no-colors")
}

// runCommand runs a read-only command and returns its standard output. A
// context that ends first is reported as such, not as a command failure.
func runCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.WaitDelay = waitDelay
	err := cmd.Run()

	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, commandError(name, err, stderr.String())
	}
	return stdout.Bytes(), nil
}

// commandError classifies a failed command by the error type. The message
// names the tool and its own stderr, so the user knows what to fix.
func commandError(name string, err error, stderr string) error {
	var execErr *exec.Error
	if errors.As(err, &execErr) && errors.Is(execErr.Err, exec.ErrNotFound) {
		return fmt.Errorf("%w: %s", ErrToolNotFound, name)
	}

	cause := strings.TrimSpace(stderr)
	if cause == "" {
		cause = err.Error()
	}
	return fmt.Errorf("%w: %s: %s", ErrServiceUnavailable, name, cause)
}
