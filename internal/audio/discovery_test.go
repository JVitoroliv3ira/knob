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
	infoFixture   = []byte(`{"server_name":"PulseAudio (on PipeWire 1.2.7)"}`)
)

func TestDiscoverDefaultDevices(t *testing.T) {
	info := []byte(`{"server_name":"PulseAudio (on PipeWire 1.2.7)","default_sink_name":"sink-b","default_source_name":"shared"}`)
	sinks := []byte(`[{"name":"sink-a","description":"Same"},{"name":"sink-b","description":"Same"}]`)
	sources := []byte(`[{"name":"shared","description":"Same","monitor_source":""},{"name":"sink-b","description":"Same","monitor_source":""}]`)
	responses := [][]byte{info, sinks, sources}
	call := 0
	snapshot, err := discover(context.Background(), "linux", time.Second, func(context.Context, ...string) ([]byte, error) {
		result := responses[call]
		call++
		return result, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.DefaultOutputID != "pactl:output:sink-b" || snapshot.DefaultInputID != "pactl:input:shared" {
		t.Fatalf("defaults: %#v", snapshot)
	}
}

func TestDiscoverUnresolvedDefaults(t *testing.T) {
	for _, tc := range []struct{ info, wantOutput, wantInput string }{
		{`{"server_name":"PulseAudio (on PipeWire 1.2.7)","default_sink_name":"gone","default_source_name":"source"}`, "", "pactl:input:source"},
		{`{"server_name":"PulseAudio (on PipeWire 1.2.7)","default_sink_name":"sink","default_source_name":null}`, "pactl:output:sink", ""},
	} {
		t.Run(tc.info, func(t *testing.T) {
			responses := [][]byte{[]byte(tc.info), sinkFixture, sourceFixture}
			i := 0
			snapshot, err := discover(context.Background(), "linux", time.Second, func(context.Context, ...string) ([]byte, error) { v := responses[i]; i++; return v, nil })
			if err != nil {
				t.Fatal(err)
			}
			if snapshot.DefaultOutputID != tc.wantOutput || snapshot.DefaultInputID != tc.wantInput {
				t.Fatalf("defaults: %#v", snapshot)
			}
		})
	}
}

func TestDiscoverBackendIdentification(t *testing.T) {
	for _, tt := range []struct {
		name    string
		info    []byte
		wantErr error
	}{
		{"pipewire", infoFixture, nil}, {"unsupported", []byte(`{"server_name":"pulseaudio"}`), ErrUnsupportedBackend},
		{"invalid", []byte(`{`), ErrInvalidResponse}, {"null", []byte(`null`), ErrInvalidResponse}, {"empty", []byte(`{}`), ErrInvalidResponse},
		{"missing", []byte(`{"other":"x"}`), ErrInvalidResponse}, {"blank", []byte(`{"server_name":" "}`), ErrInvalidResponse},
		{"non-string", []byte(`{"server_name":3}`), ErrInvalidResponse},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			snapshot, err := discover(context.Background(), "linux", time.Second, func(_ context.Context, args ...string) ([]byte, error) {
				calls++
				if calls == 1 {
					if !reflect.DeepEqual(args, []string{"--format=json", "info"}) {
						t.Fatalf("unexpected command: %v", args)
					}
					return tt.info, nil
				}
				return []byte(`[]`), nil
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error=%v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && snapshot.BackendLabel != "PipeWire" {
				t.Errorf("label=%q", snapshot.BackendLabel)
			}
			wantCalls := 1
			if tt.wantErr == nil {
				wantCalls = 3
			}
			if len(snapshot.Devices) != 0 || calls != wantCalls {
				t.Errorf("snapshot=%#v calls=%d, want %d", snapshot, calls, wantCalls)
			}
		})
	}
}

func TestDiscoverFreshListing(t *testing.T) {
	responses := [][]byte{infoFixture, sinkFixture, sourceFixture, infoFixture, []byte(`[{"name":"changed-sink"}]`), []byte(`[]`)}
	var calls [][]string
	run := func(_ context.Context, args ...string) ([]byte, error) {
		calls = append(calls, append([]string(nil), args...))
		return responses[len(calls)-1], nil
	}
	first, err := discover(context.Background(), "linux", time.Second, run)
	if err != nil {
		t.Fatal(err)
	}
	second, err := discover(context.Background(), "linux", time.Second, run)
	if err != nil {
		t.Fatal(err)
	}
	wantCalls := [][]string{{"--format=json", "info"}, {"--format=json", "list", "sinks"}, {"--format=json", "list", "sources"}, {"--format=json", "info"}, {"--format=json", "list", "sinks"}, {"--format=json", "list", "sources"}}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Errorf("calls=%v want=%v", calls, wantCalls)
	}
	want := []Device{{ID: "pactl:output:sink", Name: "Output", Direction: Output}, {ID: "pactl:input:source", Name: "Input", Direction: Input}}
	if first.BackendLabel != "PipeWire" || !reflect.DeepEqual(first.Devices, want) {
		t.Errorf("first=%#v", first)
	}
	if len(second.Devices) != 1 || second.Devices[0].ID != "pactl:output:changed-sink" {
		t.Errorf("second=%#v", second)
	}
}

func TestDiscoverFailures(t *testing.T) {
	for _, tt := range []struct {
		name   string
		failAt int
		runErr error
		list   []byte
		want   error
		calls  int
	}{
		{"missing pactl", 1, exec.ErrNotFound, nil, ErrPactlNotFound, 1},
		{"info service error", 1, errors.New("offline"), nil, ErrServiceUnavailable, 1},
		{"sinks error", 2, errors.New("offline"), nil, ErrServiceUnavailable, 2},
		{"sources error", 3, errors.New("offline"), nil, ErrServiceUnavailable, 3},
		{"invalid sinks", 2, nil, []byte(`null`), ErrInvalidResponse, 2},
		{"invalid sources", 3, nil, []byte(`null`), ErrInvalidResponse, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			snapshot, err := discover(context.Background(), "linux", time.Second, func(context.Context, ...string) ([]byte, error) {
				calls++
				if calls == tt.failAt && tt.runErr != nil {
					return nil, tt.runErr
				}
				if calls == tt.failAt && tt.list != nil {
					return tt.list, nil
				}
				switch calls {
				case 1:
					return infoFixture, nil
				case 2:
					return sinkFixture, nil
				default:
					return sourceFixture, nil
				}
			})
			if !errors.Is(err, tt.want) || calls != tt.calls || len(snapshot.Devices) != 0 {
				t.Fatalf("snapshot=%#v err=%v calls=%d", snapshot, err, calls)
			}
			if tt.failAt > 1 && snapshot.BackendLabel != "PipeWire" {
				t.Errorf("backend label lost: %#v", snapshot)
			}
		})
	}
}

func TestDiscoverCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	snapshot, err := discover(ctx, "linux", time.Second, func(context.Context, ...string) ([]byte, error) { calls++; return nil, nil })
	if !errors.Is(err, context.Canceled) || snapshot.BackendLabel != "" || calls != 0 {
		t.Fatalf("snapshot=%#v err=%v calls=%d", snapshot, err, calls)
	}
}

func TestDiscoverDeadline(t *testing.T) {
	deadlines := []time.Time{}
	snapshot, err := discover(context.Background(), "linux", time.Second, func(ctx context.Context, args ...string) ([]byte, error) {
		d, _ := ctx.Deadline()
		deadlines = append(deadlines, d)
		switch len(deadlines) {
		case 1:
			return infoFixture, nil
		case 2:
			return sinkFixture, nil
		default:
			return sourceFixture, nil
		}
	})
	if err != nil || len(snapshot.Devices) != 2 || len(deadlines) != 3 || !deadlines[0].Equal(deadlines[1]) || !deadlines[1].Equal(deadlines[2]) {
		t.Fatalf("snapshot=%#v err=%v deadlines=%v", snapshot, err, deadlines)
	}
}
