package tui

import (
	"reflect"
	"strings"
	"testing"
)

func TestFitDelta(t *testing.T) {
	tests := []struct {
		name   string
		volume int
		delta  int
		want   int
	}{
		{name: "middle, up", volume: 76, delta: 5, want: 5},
		{name: "middle, down", volume: 76, delta: -5, want: -5},
		{name: "floor, down", volume: 0, delta: -5, want: 0},
		{name: "near floor, down", volume: 3, delta: -5, want: -3},
		{name: "near ceiling, up", volume: 148, delta: 5, want: 2},
		{name: "ceiling, up", volume: 150, delta: 5, want: 0},
		{name: "above ceiling, up", volume: 160, delta: 5, want: 0},
		{name: "above ceiling, down", volume: 160, delta: -5, want: -5},
		{name: "large up stops at ceiling", volume: 40, delta: 200, want: 110},
		{name: "large down stops at floor", volume: 40, delta: -200, want: -40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fitDelta(tt.volume, tt.delta); got != tt.want {
				t.Errorf("fitDelta(%d, %d) = %d, want %d", tt.volume, tt.delta, got, tt.want)
			}
		})
	}
}

// keyStep maps the key of a test sequence to its step: l adds 5 points and h
// removes 5.
func keyStep(t *testing.T, key string) int {
	t.Helper()
	switch key {
	case "l":
		return 5
	case "h":
		return -5
	}
	t.Fatalf("unknown key %q", key)
	return 0
}

func TestVolumeChangePressed(t *testing.T) {
	tests := []struct {
		name        string
		target      int // volume after the command already sent
		keys        string
		wantPending int
		wantTarget  int
	}{
		{name: "presses add up", target: 55, keys: "l l l", wantPending: 15, wantTarget: 70},
		{name: "presses cancel out", target: 55, keys: "l h", wantPending: 0, wantTarget: 55},
		{name: "ceiling stops the presses", target: 145, keys: "l l l", wantPending: 5, wantTarget: 150},
		{name: "h after the ceiling lowers at once", target: 145, keys: "l l l h", wantPending: 0, wantTarget: 145},
		{name: "floor stops the presses", target: 0, keys: "h h l", wantPending: 5, wantTarget: 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			change := volumeChange{target: tt.target}
			for _, key := range strings.Fields(tt.keys) {
				change = change.pressed(keyStep(t, key))
			}
			got := []int{change.pending, change.target}
			want := []int{tt.wantPending, tt.wantTarget}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("pending, target = %v, want %v", got, want)
			}
		})
	}
}
