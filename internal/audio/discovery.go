package audio

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"time"
)

var (
	// ErrUnsupportedOS indicates that audio discovery is not supported on this operating system.
	ErrUnsupportedOS = errors.New("unsupported operating system")
	// ErrPactlNotFound indicates that the pactl executable is unavailable.
	ErrPactlNotFound = errors.New("pactl executable not found")
	// ErrServiceUnavailable indicates that pactl could not query the audio service.
	ErrServiceUnavailable = errors.New("audio service unavailable")
)

const discoveryTimeout = 5 * time.Second

// Discover returns a fresh listing of audio inputs and outputs.
func Discover(ctx context.Context) ([]Device, error) {
	return discover(ctx, runtime.GOOS, discoveryTimeout, runPactl)
}

type pactlRunner func(context.Context, ...string) ([]byte, error)

func discover(ctx context.Context, goos string, timeout time.Duration, run pactlRunner) ([]Device, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if goos != "linux" {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedOS, goos)
	}

	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := requestCtx.Err(); err != nil {
		return nil, err
	}

	// NOTE: Keep this query local while pactl is the only backend.
	// If another backend is added, revisit how discovery separates backend-specific logic.
	query := func(direction Direction, args ...string) ([]Device, error) {
		if err := requestCtx.Err(); err != nil {
			return nil, err
		}
		data, err := run(requestCtx, args...)
		if ctxErr := requestCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, err
			}
			if errors.Is(err, exec.ErrNotFound) || errors.Is(err, ErrPactlNotFound) {
				return nil, fmt.Errorf("%w: %v", ErrPactlNotFound, err)
			}
			return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
		}
		devices, err := decodePactlList(requestCtx, data, direction)
		if ctxErr := requestCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if err != nil {
			return nil, fmt.Errorf("decode pactl %s: %w", directionName(direction), err)
		}
		return devices, nil
	}

	sinks, err := query(Output, "--format=json", "list", "sinks")
	if err != nil {
		return nil, classifyDiscoveryError("query pactl sinks", err)
	}
	sources, err := query(Input, "--format=json", "list", "sources")
	if err != nil {
		return nil, classifyDiscoveryError("query pactl sources", err)
	}
	if err := requestCtx.Err(); err != nil {
		return nil, err
	}

	devices := make([]Device, 0, len(sinks)+len(sources))
	devices = append(devices, sinks...)
	devices = append(devices, sources...)
	if err := requestCtx.Err(); err != nil {
		return nil, err
	}
	return devices, nil
}

func classifyDiscoveryError(operation string, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return fmt.Errorf("%s: %w", operation, err)
}

func directionName(direction Direction) string {
	if direction == Output {
		return "sinks"
	}
	return "sources"
}
