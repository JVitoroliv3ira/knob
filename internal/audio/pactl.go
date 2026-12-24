package audio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// pactl changes the audio through the PulseAudio API that pipewire-pulse serves.
const pactl = "pactl"

// volumeArgs returns the pactl arguments that add delta points to a device.
// The "--" keeps a negative delta from being read as an option.
func volumeArgs(direction Direction, name string, delta int) []string {
	command := "set-sink-volume"
	if direction == Input {
		command = "set-source-volume"
	}
	return []string{"--", command, name, fmt.Sprintf("%+d%%", delta)}
}

// runControl runs a command that changes the audio and waits for it to end.
// LC_ALL=C keeps the cause in English, because the tool translates its
// messages and the interface shows them as they are.
func runControl(ctx context.Context, timeout time.Duration, name string, args ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	running, stop := context.WithTimeout(ctx, timeout)
	defer stop()

	var stderr bytes.Buffer
	cmd := exec.CommandContext(running, name, args...)
	cmd.Stderr = &stderr
	cmd.WaitDelay = waitDelay
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	err := cmd.Run()
	if err == nil {
		return nil
	}
	// The caller's context is checked first, so a cancel is not reported as a
	// timeout of this command.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if errors.Is(running.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%w: %s", ErrTimeout, name)
	}
	return commandError(ErrRefused, name, err, stderr.String())
}

// muteArgs returns the pactl arguments that set the final mute state of a
// device. Setting the state, and not toggling it, keeps a change made by
// another program from being undone by mistake.
func muteArgs(direction Direction, name string, muted bool) []string {
	command := "set-sink-mute"
	if direction == Input {
		command = "set-source-mute"
	}
	state := "0"
	if muted {
		state = "1"
	}
	return []string{"--", command, name, state}
}

// defaultArgs returns the pactl arguments that make a device the default of its
// direction. The system keeps the choice, so it lasts after Knob closes.
func defaultArgs(direction Direction, name string) []string {
	command := "set-default-sink"
	if direction == Input {
		command = "set-default-source"
	}
	return []string{"--", command, name}
}
