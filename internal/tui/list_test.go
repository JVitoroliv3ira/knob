package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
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
		{name: "3 fit in 8 rows", total: 3, selected: 2, rows: 8, first: 0, count: 3, label: ""},
		{name: "4 scroll in 8 rows", total: 4, selected: 0, rows: 8, first: 0, count: 2, label: "↓ 2 more"},
		{name: "8 in middle of 8 rows", total: 8, selected: 4, rows: 8, first: 3, count: 2, label: "↑ 3 more · ↓ 3 more"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := visibleWindow(tt.total, tt.selected, tt.rows)
			if w.first != tt.first || w.count != tt.count {
				t.Errorf("window = %+v, want first %d count %d", w, tt.first, tt.count)
			}
			if got := hiddenLabel(tt.total, w, i18n.English); got != tt.label {
				t.Errorf("hiddenLabel = %q, want %q", got, tt.label)
			}
		})
	}
}

func TestListHeight(t *testing.T) {
	tests := []struct {
		total, rows, want int
	}{
		{total: 0, rows: 8, want: 1},
		{total: 1, rows: 8, want: 2},
		{total: 3, rows: 8, want: 8},
		{total: 4, rows: 8, want: 8},
		{total: 2, rows: 17, want: 5},
		{total: 6, rows: 17, want: 17},
		{total: 7, rows: 17, want: 17},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d devices in %d rows", tt.total, tt.rows), func(t *testing.T) {
			if got := listHeight(tt.total, tt.rows); got != tt.want {
				t.Errorf("listHeight(%d, %d) = %d, want %d", tt.total, tt.rows, got, tt.want)
			}
		})
	}
}

// TestListHeightMatchesListText compares the height with the lines really
// drawn: if they differed, the block would move when the tab changes.
func TestListHeightMatchesListText(t *testing.T) {
	const rows = 17
	for total := 1; total <= 8; total++ {
		t.Run(fmt.Sprintf("%d devices", total), func(t *testing.T) {
			drawn := listText(newList(numberedOutputs(total)), rows, 58, i18n.English, newStyles(theme{}))
			if got, want := listHeight(total, rows), strings.Count(drawn, "\n")+1; got != want {
				t.Errorf("listHeight(%d, %d) = %d, but listText draws %d lines", total, rows, got, want)
			}
		})
	}
}

// outputsOf returns outputs with the given IDs, the one named def being the
// default.
func outputsOf(def string, ids ...string) []audio.Device {
	var devices []audio.Device
	for _, id := range ids {
		devices = append(devices, audio.Device{ID: id, Name: id, Direction: audio.Output, Default: boolPtr(id == def)})
	}
	return devices
}

// TestListUpdated checks that a new list keeps the selection on the same
// device, and otherwise falls back to the position or the default.
func TestListUpdated(t *testing.T) {
	tests := []struct {
		name     string
		before   []audio.Device
		selected string
		after    []audio.Device
		want     string
	}{
		{name: "reordered keeps the device", before: outputsOf("", "a", "b", "c"), selected: "b",
			after: outputsOf("", "c", "b", "a"), want: "b"},
		{name: "reordered first device stays selected, not its old position", before: outputsOf("", "a", "b", "c"), selected: "a",
			after: outputsOf("", "c", "b", "a"), want: "a"},
		{name: "reordered last device stays selected, not its old position", before: outputsOf("", "a", "b", "c"), selected: "c",
			after: outputsOf("", "c", "b", "a"), want: "c"},
		{name: "removed device keeps the position", before: outputsOf("", "a", "b", "c"), selected: "b",
			after: outputsOf("", "a", "c"), want: "c"},
		{name: "removed last device goes to the new last", before: outputsOf("", "a", "b", "c"), selected: "c",
			after: outputsOf("", "a", "b"), want: "b"},
		{name: "empty list selects nothing", before: outputsOf("", "a", "b", "c"), selected: "b",
			after: nil, want: ""},
		{name: "from empty selects the default", before: nil,
			after: outputsOf("b", "a", "b"), want: "b"},
		{name: "new default does not move the selection", before: outputsOf("", "a", "b"), selected: "a",
			after: outputsOf("b", "a", "b"), want: "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := list{devices: tt.before}
			for i, d := range tt.before {
				if d.ID == tt.selected {
					l.selected = i
				}
			}

			got := l.updated(tt.after)
			selected := ""
			if len(got.devices) > 0 {
				selected = got.devices[got.selected].ID
			}
			if selected != tt.want {
				t.Errorf("selected = %q, want %q", selected, tt.want)
			}
		})
	}
}
