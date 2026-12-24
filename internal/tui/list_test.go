package tui

import (
	"testing"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

func boolPtr(b bool) *bool { return &b }

func TestNewListSelection(t *testing.T) {
	tests := []struct {
		name    string
		devices []audio.Device
		want    int
	}{
		{name: "default in the middle", devices: []audio.Device{
			{Name: "a", Default: boolPtr(false)},
			{Name: "b", Default: boolPtr(true)},
			{Name: "c", Default: boolPtr(false)},
		}, want: 1},
		{name: "no default selects first", devices: []audio.Device{
			{Name: "a", Default: boolPtr(false)},
			{Name: "b", Default: boolPtr(false)},
		}, want: 0},
		{name: "unknown default selects first", devices: []audio.Device{
			{Name: "a"},
			{Name: "b", Default: nil},
		}, want: 0},
		{name: "empty list selects zero", devices: nil, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newList(tt.devices).selected; got != tt.want {
				t.Errorf("selected = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestListMoved(t *testing.T) {
	three := []audio.Device{{Name: "a"}, {Name: "b"}, {Name: "c"}}

	tests := []struct {
		name    string
		devices []audio.Device
		start   int
		delta   int
		want    int
	}{
		{name: "down from first", devices: three, start: 0, delta: 1, want: 1},
		{name: "up from first stops at top", devices: three, start: 0, delta: -1, want: 0},
		{name: "down from last stops at bottom", devices: three, start: 2, delta: 1, want: 2},
		{name: "empty list stays at zero", devices: nil, start: 0, delta: 1, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := list{devices: tt.devices, selected: tt.start}
			if got := l.moved(tt.delta).selected; got != tt.want {
				t.Errorf("selected = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestVisibleWindow(t *testing.T) {
	tests := []struct {
		name                  string
		total, selected, rows int
		first, count          int
		label                 string
	}{
		{name: "empty list", total: 0, selected: 0, rows: 9, first: 0, count: 0, label: ""},
		{name: "3 fit with room", total: 3, selected: 2, rows: 9, first: 0, count: 3, label: ""},
		{name: "4 fit exactly", total: 4, selected: 0, rows: 11, first: 0, count: 4, label: ""},
		{name: "4 need one scroll row", total: 4, selected: 0, rows: 10, first: 0, count: 3, label: "↓ 1 more"},
		{name: "8 at top", total: 8, selected: 0, rows: 9, first: 0, count: 3, label: "↓ 5 more"},
		{name: "8 in middle", total: 8, selected: 4, rows: 9, first: 3, count: 3, label: "↑ 3 more · ↓ 2 more"},
		{name: "8 at bottom", total: 8, selected: 7, rows: 9, first: 5, count: 3, label: "↑ 5 more"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := visibleWindow(tt.total, tt.selected, tt.rows)
			if w.first != tt.first || w.count != tt.count {
				t.Errorf("window = %+v, want first %d count %d", w, tt.first, tt.count)
			}
			if got := hiddenLabel(tt.total, w); got != tt.label {
				t.Errorf("hiddenLabel = %q, want %q", got, tt.label)
			}
		})
	}
}
