package audio

import (
	"context"
	"errors"
	"os/exec"
	"reflect"
	"testing"
	"time"
)

var (
	sinkFixture   = []byte(`[{"name":"sink","description":"Output"}]`)
	sourceFixture = []byte(`[{"name":"source","description":"Input","monitor_source":""}]`)
)

func TestDiscoverFreshListing(t *testing.T) {
	responses := [][]byte{sinkFixture, sourceFixture, []byte(`[{"name":"changed-sink"}]`), []byte(`[]`)}
	var calls [][]string
	run := func(_ context.Context, args ...string) ([]byte, error) {
		calls = append(calls, append([]string(nil), args...))
		response := responses[len(calls)-1]
		return response, nil
	}

	first, err := discover(context.Background(), "linux", time.Second, run)
	if err != nil {
		t.Fatalf("first discover: %v", err)
	}
	second, err := discover(context.Background(), "linux", time.Second, run)
	if err != nil {
		t.Fatalf("second discover: %v", err)
	}

	wantCalls := [][]string{
		{"--format=json", "list", "sinks"},
		{"--format=json", "list", "sources"},
		{"--format=json", "list", "sinks"},
		{"--format=json", "list", "sources"},
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Errorf("calls = %#v, want %#v", calls, wantCalls)
	}
	if got, want := first, []Device{{ID: "pactl:output:sink", Name: "Output", Direction: Output}, {ID: "pactl:input:source", Name: "Input", Direction: Input}}; !reflect.DeepEqual(got, want) {
		t.Errorf("first devices = %#v, want %#v", got, want)
	}
	if got, want := second, []Device{{ID: "pactl:output:changed-sink", Name: "changed-sink", Direction: Output}}; !reflect.DeepEqual(got, want) {
		t.Errorf("second devices = %#v, want %#v", got, want)
	}
}

func TestDiscoverEmptyDirections(t *testing.T) {
	tests := []struct {
		name       string
		sinks      []byte
		sources    []byte
		wantCount  int
		wantInputs int
		wantOuts   int
	}{
		{name: "both empty", sinks: []byte(`[]`), sources: []byte(`[]`)},
		{name: "only sinks", sinks: sinkFixture, sources: []byte(`[]`), wantCount: 1, wantOuts: 1},
		{name: "only sources", sinks: []byte(`[]`), sources: sourceFixture, wantCount: 1, wantInputs: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			responses := [][]byte{tt.sinks, tt.sources}
			index := 0
			devices, err := discover(context.Background(), "linux", time.Second, func(context.Context, ...string) ([]byte, error) {
				response := responses[index]
				index++
				return response, nil
			})
			if err != nil {
				t.Fatalf("discover: %v", err)
			}
			if len(devices) != tt.wantCount {
				t.Fatalf("got %d devices, want %d: %#v", len(devices), tt.wantCount, devices)
			}
			inputs, outputs := 0, 0
			for _, device := range devices {
				switch device.Direction {
				case Input:
					inputs++
				case Output:
					outputs++
				default:
					t.Errorf("unexpected direction %q", device.Direction)
				}
			}
			if inputs != tt.wantInputs || outputs != tt.wantOuts {
				t.Errorf("directions: inputs=%d outputs=%d, want inputs=%d outputs=%d", inputs, outputs, tt.wantInputs, tt.wantOuts)
			}
		})
	}
}

func TestDiscoverFailures(t *testing.T) {
	tests := []struct {
		name      string
		goos      string
		failAt    int
		response  []byte
		err       error
		wantErr   error
		wantCalls int
	}{
		{name: "unsupported OS", goos: "darwin", wantErr: ErrUnsupportedOS},
		{name: "missing pactl", goos: "linux", failAt: 1, err: exec.ErrNotFound, wantErr: ErrPactlNotFound, wantCalls: 1},
		{name: "sink command failure", goos: "linux", failAt: 1, err: errors.New("backend unavailable"), wantErr: ErrServiceUnavailable, wantCalls: 1},
		{name: "source command failure", goos: "linux", failAt: 2, err: errors.New("backend unavailable"), wantErr: ErrServiceUnavailable, wantCalls: 2},
		{name: "malformed sinks", goos: "linux", failAt: 1, response: []byte(`null`), wantErr: ErrInvalidResponse, wantCalls: 1},
		{name: "malformed sources after sinks", goos: "linux", failAt: 2, response: []byte(`null`), wantErr: ErrInvalidResponse, wantCalls: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			devices, err := discover(context.Background(), tt.goos, time.Second, func(context.Context, ...string) ([]byte, error) {
				calls++
				if calls == tt.failAt && tt.err != nil {
					return nil, tt.err
				}
				if tt.response != nil && calls == tt.failAt {
					return tt.response, nil
				}
				if calls%2 == 1 {
					return sinkFixture, nil
				}
				return sourceFixture, nil
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
			if devices != nil {
				t.Errorf("devices = %#v, want nil on failure", devices)
			}
			if calls != tt.wantCalls {
				t.Errorf("calls = %d, want %d (no retry/fallback)", calls, tt.wantCalls)
			}
		})
	}
}

func TestDiscoverCancellation(t *testing.T) {
	t.Run("pre-canceled starts no commands", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		calls := 0
		devices, err := discover(ctx, "linux", time.Second, func(context.Context, ...string) ([]byte, error) {
			calls++
			return sinkFixture, nil
		})
		if !errors.Is(err, context.Canceled) || devices != nil || calls != 0 {
			t.Fatalf("devices=%#v err=%v calls=%d, want nil, canceled, zero", devices, err, calls)
		}
	})

	t.Run("cancel during sources returns no partial list", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		calls := 0
		started := make(chan struct{})
		done := make(chan struct{})
		go func() {
			defer close(done)
			devices, err := discover(ctx, "linux", time.Second, func(callCtx context.Context, _ ...string) ([]byte, error) {
				calls++
				if calls == 1 {
					return sinkFixture, nil
				}
				close(started)
				<-callCtx.Done()
				return nil, callCtx.Err()
			})
			if devices != nil || !errors.Is(err, context.Canceled) {
				t.Errorf("devices=%#v err=%v, want nil and context.Canceled", devices, err)
			}
		}()
		waitForSignal(t, started, "source query start")
		cancel()
		waitForSignal(t, done, "discovery cancellation")
	})
}

func waitForSignal(t *testing.T, signal <-chan struct{}, description string) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", description)
	}
}

func TestDiscoverDeadline(t *testing.T) {
	t.Run("shared overall budget", func(t *testing.T) {
		deadlines := make([]time.Time, 0, 2)
		devices, err := discover(context.Background(), "linux", 30*time.Second, func(ctx context.Context, _ ...string) ([]byte, error) {
			deadline, ok := ctx.Deadline()
			if !ok {
				t.Error("query context has no deadline")
			} else {
				deadlines = append(deadlines, deadline)
			}
			if len(deadlines) == 1 {
				return sinkFixture, nil
			}
			return sourceFixture, nil
		})
		if err != nil || devices == nil {
			t.Fatalf("devices=%#v err=%v, want success", devices, err)
		}
		if len(deadlines) != 2 || !deadlines[0].Equal(deadlines[1]) {
			t.Errorf("query deadlines = %v, want same deadline", deadlines)
		}
	})

	t.Run("bounded by earlier caller deadline", func(t *testing.T) {
		callerDeadline := time.Now().Add(time.Second)
		ctx, cancel := context.WithDeadline(context.Background(), callerDeadline)
		defer cancel()
		deadlines := make([]time.Time, 0, 2)
		_, err := discover(ctx, "linux", time.Minute, func(queryCtx context.Context, _ ...string) ([]byte, error) {
			deadline, _ := queryCtx.Deadline()
			deadlines = append(deadlines, deadline)
			if len(deadlines) == 1 {
				return sinkFixture, nil
			}
			return sourceFixture, nil
		})
		if err != nil {
			t.Fatalf("discover: %v", err)
		}
		if len(deadlines) != 2 || !deadlines[0].Equal(deadlines[1]) || deadlines[0].After(callerDeadline) {
			t.Errorf("query deadlines = %v, want same and no later than caller deadline %v", deadlines, callerDeadline)
		}
	})

	t.Run("budget expiry returns no devices", func(t *testing.T) {
		started := make(chan struct{})
		done := make(chan struct{})
		go func() {
			defer close(done)
			devices, err := discover(context.Background(), "linux", 20*time.Millisecond, func(ctx context.Context, _ ...string) ([]byte, error) {
				close(started)
				<-ctx.Done()
				return nil, ctx.Err()
			})
			if devices != nil || !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("devices=%#v err=%v, want nil and context.DeadlineExceeded", devices, err)
			}
		}()
		waitForSignal(t, started, "first query start")
		waitForSignal(t, done, "request deadline")
	})
}
