package audio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

// streamPipeWire sends the object batches of the PipeWire session, starting
// with its current state, until ctx ends or the stream fails. It is read-only.
func streamPipeWire(ctx context.Context, batches chan<- []byte) error {
	return streamCommand(ctx, batches, "pw-dump", "--monitor", "--no-colors")
}

// streamCommand runs a read-only command and sends each JSON value of its
// output as a batch. The stream is expected to run as long as the command
// does, so any end of it is an error, even with status 0. Canceling ctx stops
// the command, and the error is then the context's.
func streamCommand(ctx context.Context, batches chan<- []byte, name string, args ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	running, stop := context.WithCancel(ctx)
	defer stop()

	// The output goes through a pipe, not directly to the reader. A child that
	// keeps the output open then cannot block the reader past WaitDelay.
	output, pipe := io.Pipe()
	var stderr bytes.Buffer
	cmd := exec.CommandContext(running, name, args...)
	cmd.Stdout = pipe
	cmd.Stderr = &stderr
	cmd.WaitDelay = waitDelay
	if err := cmd.Start(); err != nil {
		return commandError(name, err, "")
	}
	exited := make(chan error, 1)
	go func() {
		// Closing the pipe after Wait ends the reader once all output is read.
		exited <- cmd.Wait()
		_ = pipe.Close()
	}()

	readErr := sendBatches(running, json.NewDecoder(output), batches)
	stop()
	// Closing the reader unblocks a copy still waiting to write, so Wait returns.
	_ = output.Close()
	waitErr := <-exited

	if err := ctx.Err(); err != nil {
		return err
	}
	if readErr != nil {
		return readErr
	}
	if waitErr != nil {
		return commandError(name, waitErr, stderr.String())
	}
	return endedError(name, stderr.String())
}

// sendBatches reads the JSON values of a stream and sends each one. It returns
// nil when the stream ends, and an invalid response when a value is malformed.
// A value cut off by the end of the stream is not malformed: the status of the
// command says why the stream ended.
func sendBatches(ctx context.Context, decoder *json.Decoder, batches chan<- []byte) error {
	for {
		var batch json.RawMessage
		err := decoder.Decode(&batch)
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil
		}
		if err != nil {
			return invalidResponse("stream: %v", err)
		}
		select {
		case batches <- batch:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// endedError reports a stream that ended while the command exited with
// status 0. The command should have kept running.
func endedError(name, stderr string) error {
	cause := strings.TrimSpace(stderr)
	if cause == "" {
		return fmt.Errorf("%w: %s: output ended", ErrServiceUnavailable, name)
	}
	return fmt.Errorf("%w: %s: %s", ErrServiceUnavailable, name, cause)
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
