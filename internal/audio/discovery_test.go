package audio

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/text/language"
)

func endpointFor(id, name string, direction Direction, port string) endpoint {
	return endpoint{
		device: Device{ID: id, Name: name, Direction: direction},
		port:   port,
	}
}

func TestFinishDevices(t *testing.T) {
	tests := []struct {
		name      string
		endpoints []endpoint
		want      []Device
	}{
		{
			name:      "empty list is not nil",
			endpoints: []endpoint{},
			want:      []Device{},
		},
		{
			name: "outputs come before inputs",
			endpoints: []endpoint{
				endpointFor("input:a", "A", Input, ""),
				endpointFor("output:b", "B", Output, ""),
			},
			want: []Device{
				{ID: "output:b", Name: "B", Direction: Output},
				{ID: "input:a", Name: "A", Direction: Input},
			},
		},
		{
			name: "names sort within a direction",
			endpoints: []endpoint{
				endpointFor("output:fone", "Fone", Output, ""),
				endpointFor("output:caixa", "Caixa", Output, ""),
			},
			want: []Device{
				{ID: "output:caixa", Name: "Caixa", Direction: Output},
				{ID: "output:fone", Name: "Fone", Direction: Output},
			},
		},
		{
			name: "equal names sort by ID",
			endpoints: []endpoint{
				endpointFor("output:b", "Fone", Output, ""),
				endpointFor("output:a", "Fone", Output, ""),
			},
			want: []Device{
				{ID: "output:a", Name: "Fone", Direction: Output},
				{ID: "output:b", Name: "Fone", Direction: Output},
			},
		},
		{
			name: "repeated name in one direction gets the port",
			endpoints: []endpoint{
				endpointFor("output:fones", "Áudio interno", Output, "Fones"),
				endpointFor("output:alto", "Áudio interno", Output, "Alto-falantes"),
			},
			want: []Device{
				{ID: "output:alto", Name: "Áudio interno · Alto-falantes", Direction: Output},
				{ID: "output:fones", Name: "Áudio interno · Fones", Direction: Output},
			},
		},
		{
			name: "only the device with a port gets it",
			endpoints: []endpoint{
				endpointFor("output:sem", "Fone", Output, ""),
				endpointFor("output:hdmi", "Fone", Output, "HDMI"),
			},
			want: []Device{
				{ID: "output:sem", Name: "Fone", Direction: Output},
				{ID: "output:hdmi", Name: "Fone · HDMI", Direction: Output},
			},
		},
		{
			name: "same name in different directions keeps the name",
			endpoints: []endpoint{
				endpointFor("input:fone", "Fone", Input, "Microfone"),
				endpointFor("output:fone", "Fone", Output, "Fones"),
			},
			want: []Device{
				{ID: "output:fone", Name: "Fone", Direction: Output},
				{ID: "input:fone", Name: "Fone", Direction: Input},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := finishDevices(tt.endpoints, language.Tag{})
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("finishDevices() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func returns(data []byte, err error) func(context.Context) ([]byte, error) {
	return func(context.Context) ([]byte, error) { return data, err }
}

func TestListDevices(t *testing.T) {
	sink := nodeJSON(61, "Audio/Sink", "out.a", "Saída A", "", okValues)
	errBoom := errors.New("boom")
	tests := []struct {
		name      string
		query     func(context.Context) ([]byte, error)
		wantCount int
		wantErr   error
	}{
		{name: "valid response", query: returns(dumpJSON(sink), nil), wantCount: 1},
		{name: "no devices is an empty list", query: returns([]byte("[]"), nil), wantCount: 0},
		{name: "invalid response", query: returns([]byte("{}"), nil), wantErr: ErrInvalidResponse},
		{name: "tool not found", query: returns(nil, ErrToolNotFound), wantErr: ErrToolNotFound},
		{name: "service unavailable", query: returns(nil, ErrServiceUnavailable), wantErr: ErrServiceUnavailable},
		{name: "unexpected query failure", query: returns(nil, errBoom), wantErr: errBoom},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			devices, err := listDevices(t.Context(), language.Tag{}, tt.query)
			checkListDevices(t, devices, err, tt.wantCount, tt.wantErr)
		})
	}
}

// checkListDevices asserts either the expected error with no devices, or a
// successful non-nil list of the expected size.
func checkListDevices(t *testing.T, devices []Device, err error, wantCount int, wantErr error) {
	t.Helper()
	if wantErr != nil {
		if !errors.Is(err, wantErr) {
			t.Fatalf("error = %v, want %v", err, wantErr)
		}
		if devices != nil {
			t.Fatalf("devices = %+v, want nil on failure", devices)
		}
		return
	}
	if err != nil {
		t.Fatalf("listDevices() error = %v", err)
	}
	if devices == nil || len(devices) != wantCount {
		t.Fatalf("devices = %+v, want %d non-nil", devices, wantCount)
	}
}

func TestListDevicesStops(t *testing.T) {
	blocking := func(ctx context.Context) ([]byte, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}

	t.Run("timeout after the query limit", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			devices, err := listDevices(t.Context(), language.Tag{}, blocking)
			if !errors.Is(err, ErrTimeout) {
				t.Fatalf("error = %v, want ErrTimeout", err)
			}
			if devices != nil {
				t.Fatalf("devices = %+v, want nil", devices)
			}
			if elapsed := time.Since(start); elapsed > 5*time.Second {
				t.Fatalf("query took %v, want at most 5s", elapsed)
			}
		})
	})

	t.Run("caller cancellation", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan error, 1)
			go func() {
				_, err := listDevices(ctx, language.Tag{}, blocking)
				done <- err
			}()
			cancel()
			if err := <-done; !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want context.Canceled", err)
			}
		})
	})
}

func TestFinishDevicesLanguage(t *testing.T) {
	tests := []struct {
		name      string
		lang      language.Tag
		endpoints []endpoint
		want      []Device
	}{
		{
			name: "accent does not move the base letter",
			endpoints: []endpoint{
				endpointFor("output:z", "Zeta", Output, ""),
				endpointFor("output:a", "Áudio interno", Output, ""),
				endpointFor("output:s", "soundcore", Output, ""),
			},
			want: []Device{
				{ID: "output:a", Name: "Áudio interno", Direction: Output},
				{ID: "output:s", Name: "soundcore", Direction: Output},
				{ID: "output:z", Name: "Zeta", Direction: Output},
			},
		},
		{
			name: "case does not change the position, ID breaks the tie",
			endpoints: []endpoint{
				endpointFor("output:b", "fone", Output, ""),
				endpointFor("output:a", "Fone", Output, ""),
			},
			want: []Device{
				{ID: "output:a", Name: "Fone", Direction: Output},
				{ID: "output:b", Name: "fone", Direction: Output},
			},
		},
		{
			name: "outputs come before inputs",
			endpoints: []endpoint{
				endpointFor("input:a", "Áudio", Input, ""),
				endpointFor("output:z", "Zeta", Output, ""),
			},
			want: []Device{
				{ID: "output:z", Name: "Zeta", Direction: Output},
				{ID: "input:a", Name: "Áudio", Direction: Input},
			},
		},
		{
			name:      "portuguese",
			lang:      language.BrazilianPortuguese,
			endpoints: []endpoint{endpointFor("output:z", "Zeta", Output, ""), endpointFor("output:o", "Öl", Output, "")},
			want: []Device{
				{ID: "output:o", Name: "Öl", Direction: Output},
				{ID: "output:z", Name: "Zeta", Direction: Output},
			},
		},
		{
			name:      "swedish",
			lang:      language.Swedish,
			endpoints: []endpoint{endpointFor("output:z", "Zeta", Output, ""), endpointFor("output:o", "Öl", Output, "")},
			want: []Device{
				{ID: "output:z", Name: "Zeta", Direction: Output},
				{ID: "output:o", Name: "Öl", Direction: Output},
			},
		},
		{
			name:      "zero value is portuguese",
			lang:      language.Tag{},
			endpoints: []endpoint{endpointFor("output:z", "Zeta", Output, ""), endpointFor("output:o", "Öl", Output, "")},
			want: []Device{
				{ID: "output:o", Name: "Öl", Direction: Output},
				{ID: "output:z", Name: "Zeta", Direction: Output},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := finishDevices(tt.endpoints, tt.lang)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("finishDevices() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
