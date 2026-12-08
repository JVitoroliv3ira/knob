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
	ErrUnsupportedOS      = errors.New("unsupported operating system")
	ErrUnsupportedBackend = errors.New("unsupported audio backend")
	ErrPactlNotFound      = errors.New("pactl executable not found")
	ErrServiceUnavailable = errors.New("audio service unavailable")
)

const discoveryTimeout = 5 * time.Second

type Snapshot struct {
	BackendLabel    string
	Devices         []Device
	DefaultOutputID string
	DefaultInputID  string
}

func Discover(ctx context.Context) (Snapshot, error) {
	return discover(ctx, runtime.GOOS, discoveryTimeout, runPactl)
}

type pactlRunner func(context.Context, ...string) ([]byte, error)

func discover(ctx context.Context, goos string, timeout time.Duration, run pactlRunner) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	if goos != "linux" {
		return Snapshot{}, fmt.Errorf("%w: %s", ErrUnsupportedOS, goos)
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := requestCtx.Err(); err != nil {
		return Snapshot{}, err
	}

	query := func(args ...string) ([]byte, error) {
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
		return data, nil
	}
	info, err := query("--format=json", "info")
	if err != nil {
		return Snapshot{}, classifyDiscoveryError("query pactl info", err)
	}
	decodedInfo, err := decodePactlInfo(info)
	if ctxErr := requestCtx.Err(); ctxErr != nil {
		return Snapshot{}, ctxErr
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("decode pactl info: %w", err)
	}
	snapshot := Snapshot{BackendLabel: decodedInfo.backendLabel}
	queryList := func(direction Direction, args ...string) ([]Device, error) {
		data, err := query(args...)
		if err != nil {
			return nil, err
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
	sinks, err := queryList(Output, "--format=json", "list", "sinks")
	if err != nil {
		return snapshot, classifyDiscoveryError("query pactl sinks", err)
	}
	sources, err := queryList(Input, "--format=json", "list", "sources")
	if err != nil {
		return snapshot, classifyDiscoveryError("query pactl sources", err)
	}
	if err := requestCtx.Err(); err != nil {
		return snapshot, err
	}
	snapshot.Devices = make([]Device, 0, len(sinks)+len(sources))
	snapshot.Devices = append(snapshot.Devices, sinks...)
	snapshot.Devices = append(snapshot.Devices, sources...)
	for _, device := range sinks {
		if device.ID == pactlDeviceID(Output, decodedInfo.defaultSinkName) {
			snapshot.DefaultOutputID = device.ID
			break
		}
	}
	for _, device := range sources {
		if device.ID == pactlDeviceID(Input, decodedInfo.defaultSourceName) {
			snapshot.DefaultInputID = device.ID
			break
		}
	}
	return snapshot, nil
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
