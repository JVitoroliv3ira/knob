package audio

import (
	"errors"
	"testing"
)

func TestDecodePactlInfoDefaults(t *testing.T) {
	for _, tc := range []struct{ name, json, sink, source string }{
		{"valid", `,"default_sink_name":"sink","default_source_name":"source"`, "sink", "source"},
		{"absent", ``, "", ""}, {"null", `,"default_sink_name":null,"default_source_name":null`, "", ""},
		{"blank", `,"default_sink_name":"  ","default_source_name":""`, "", ""},
		{"wrong-type", `,"default_sink_name":4,"default_source_name":false`, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			info, err := decodePactlInfo([]byte(`{"server_name":"PulseAudio (on PipeWire 1.2.7)"` + tc.json + `}`))
			if err != nil || info.defaultSinkName != tc.sink || info.defaultSourceName != tc.source {
				t.Fatalf("info=%#v err=%v", info, err)
			}
		})
	}
}

func TestDecodePactlInfo(t *testing.T) {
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
			info, err := decodePactlInfo([]byte(tt.data))
			got := info.backendLabel
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Fatalf("decodePactlBackend() = %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
