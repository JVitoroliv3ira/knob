package audio

import (
	"errors"
	"testing"
)

func TestDecodePactlBackend(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    string
		wantErr error
	}{
		{"pipewire", `{"server_name":"PulseAudio (on PipeWire 1.2.7)"}`, "PipeWire", nil},
		{"unsupported", `{"server_name":"pulseaudio"}`, "", ErrUnsupportedBackend},
		{"invalid json", `{`, "", ErrInvalidResponse},
		{"null", `null`, "", ErrInvalidResponse},
		{"empty object", `{}`, "", ErrInvalidResponse},
		{"missing", `{"other":"x"}`, "", ErrInvalidResponse},
		{"empty", `{"server_name":""}`, "", ErrInvalidResponse},
		{"whitespace", `{"server_name":"  "}`, "", ErrInvalidResponse},
		{"non-string", `{"server_name":42}`, "", ErrInvalidResponse},
		{"blank version", `{"server_name":"PulseAudio (on PipeWire )"}`, "", ErrUnsupportedBackend},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodePactlBackend([]byte(tt.data))
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Fatalf("decodePactlBackend() = %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
