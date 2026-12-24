package audio

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fakePactl replaces PATH with a directory that holds only a fake pactl, so no
// test touches the real audio. The fake writes LC_ALL and its arguments, one
// per line, to the returned file.
func fakePactl(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	record := filepath.Join(dir, "record")
	script := `{ echo "LC_ALL=$LC_ALL"; for arg in "$@"; do echo "$arg"; done; } > ` + record
	if err := os.WriteFile(filepath.Join(dir, pactl), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatalf("write fake pactl: %v", err)
	}
	t.Setenv("PATH", dir)
	return record
}

// readRecord returns the lines the fake pactl wrote.
func readRecord(t *testing.T, record string) []string {
	t.Helper()
	data, err := os.ReadFile(record)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func TestParseDeviceID(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		direction  Direction
		deviceName string
		wantErr    bool
	}{
		{name: "output", id: "output:alsa_output.pci", direction: Output, deviceName: "alsa_output.pci"},
		{name: "input with colons in the name", id: "input:bluez_input.F4:9D", direction: Input, deviceName: "bluez_input.F4:9D"},
		{name: "missing direction", id: "alsa_output.pci", wantErr: true},
		{name: "unknown direction", id: "other:x", wantErr: true},
		{name: "missing name", id: "output:", wantErr: true},
		{name: "empty", id: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			direction, name, err := parseDeviceID(tt.id)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseDeviceID(%q) error = nil, want error", tt.id)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseDeviceID(%q) error = %v", tt.id, err)
			}
			if direction != tt.direction || name != tt.deviceName {
				t.Errorf("parseDeviceID(%q) = %q, %q; want %q, %q", tt.id, direction, name, tt.direction, tt.deviceName)
			}
		})
	}
}

func TestChangeVolume(t *testing.T) {
	tests := []struct {
		name  string
		id    string
		delta int
		want  []string
	}{
		{name: "output up", id: "output:spk", delta: 5, want: []string{"--", "set-sink-volume", "spk", "+5%"}},
		{name: "output down", id: "output:spk", delta: -5, want: []string{"--", "set-sink-volume", "spk", "-5%"}},
		{name: "input up", id: "input:mic", delta: 2, want: []string{"--", "set-source-volume", "mic", "+2%"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := fakePactl(t)
			if err := ChangeVolume(t.Context(), tt.id, tt.delta); err != nil {
				t.Fatalf("ChangeVolume() error = %v", err)
			}
			got := readRecord(t, record)
			want := append([]string{"LC_ALL=C"}, tt.want...)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("pactl got %q, want %q", got, want)
			}
		})
	}
}

func TestChangeVolumeRejectsInvalidID(t *testing.T) {
	for _, id := range []string{"alsa_output.pci", "other:x", "output:", ""} {
		t.Run(id, func(t *testing.T) {
			record := fakePactl(t)
			if err := ChangeVolume(t.Context(), id, 5); err == nil {
				t.Fatalf("ChangeVolume(%q) error = nil, want error", id)
			}
			if _, err := os.Stat(record); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("pactl ran for invalid ID %q", id)
			}
		})
	}
}

func TestChangeVolumeToolNotFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := ChangeVolume(t.Context(), "output:spk", 5)
	if !errors.Is(err, ErrToolNotFound) {
		t.Fatalf("ChangeVolume() error = %v, want ErrToolNotFound", err)
	}
	if got, want := err.Error(), "audio tool not found: pactl"; got != want {
		t.Errorf("error text = %q, want %q", got, want)
	}
}

func TestSetMuted(t *testing.T) {
	tests := []struct {
		name  string
		id    string
		muted bool
		want  []string
	}{
		{name: "output mutes", id: "output:spk", muted: true, want: []string{"--", "set-sink-mute", "spk", "1"}},
		{name: "output unmutes", id: "output:spk", muted: false, want: []string{"--", "set-sink-mute", "spk", "0"}},
		{name: "input mutes", id: "input:mic", muted: true, want: []string{"--", "set-source-mute", "mic", "1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := fakePactl(t)
			if err := SetMuted(t.Context(), tt.id, tt.muted); err != nil {
				t.Fatalf("SetMuted() error = %v", err)
			}
			got := readRecord(t, record)
			want := append([]string{"LC_ALL=C"}, tt.want...)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("pactl got %q, want %q", got, want)
			}
		})
	}
}

func TestSetMutedRejectsInvalidID(t *testing.T) {
	for _, id := range []string{"alsa_output.pci", "other:x", "output:", ""} {
		t.Run(id, func(t *testing.T) {
			record := fakePactl(t)
			if err := SetMuted(t.Context(), id, true); err == nil {
				t.Fatalf("SetMuted(%q) error = nil, want error", id)
			}
			if _, err := os.Stat(record); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("pactl ran for invalid ID %q", id)
			}
		})
	}
}

func TestSetMutedToolNotFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := SetMuted(t.Context(), "output:spk", true); !errors.Is(err, ErrToolNotFound) {
		t.Fatalf("SetMuted() error = %v, want ErrToolNotFound", err)
	}
}

func TestSetDefault(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want []string
	}{
		{name: "output becomes the default sink", id: "output:spk", want: []string{"--", "set-default-sink", "spk"}},
		{name: "input with colons becomes the default source", id: "input:bluez_input.F4:9D", want: []string{"--", "set-default-source", "bluez_input.F4:9D"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := fakePactl(t)
			if err := SetDefault(t.Context(), tt.id); err != nil {
				t.Fatalf("SetDefault() error = %v", err)
			}
			got := readRecord(t, record)
			want := append([]string{"LC_ALL=C"}, tt.want...)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("pactl got %q, want %q", got, want)
			}
		})
	}
}

func TestSetDefaultRejectsInvalidID(t *testing.T) {
	for _, id := range []string{"alsa_output.pci", "other:x", "output:", ""} {
		t.Run(id, func(t *testing.T) {
			record := fakePactl(t)
			if err := SetDefault(t.Context(), id); err == nil {
				t.Fatalf("SetDefault(%q) error = nil, want error", id)
			}
			if _, err := os.Stat(record); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("pactl ran for invalid ID %q", id)
			}
		})
	}
}

func TestSetDefaultToolNotFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := SetDefault(t.Context(), "output:spk"); !errors.Is(err, ErrToolNotFound) {
		t.Fatalf("SetDefault() error = %v, want ErrToolNotFound", err)
	}
}
