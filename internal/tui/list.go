package tui

import (
	"strings"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

// list holds the devices of one tab and the index of the selected one. An
// empty list keeps selected at zero, which means nothing while it is empty.
type list struct {
	devices  []audio.Device
	selected int
}

// newList selects the default device, or the first when there is none or
// its default is unknown.
func newList(devices []audio.Device) list {
	l := list{devices: devices}
	for i, d := range devices {
		if d.Default != nil && *d.Default {
			l.selected = i
			break
		}
	}
	return l
}

// updated returns the list for a new set of devices. The selection stays on the
// same device, found by ID. When that device is gone, the selection keeps its
// position, limited to the last device. An empty list selects the default, as
// newList does.
func (l list) updated(devices []audio.Device) list {
	if len(l.devices) == 0 {
		return newList(devices)
	}
	selectedID := l.devices[l.selected].ID
	next := list{devices: devices, selected: max(0, min(l.selected, len(devices)-1))}
	for i, d := range devices {
		if d.ID == selectedID {
			next.selected = i
			break
		}
	}
	return next
}

// moved shifts the selection by delta, stopping at both ends.
func (l list) moved(delta int) list {
	if len(l.devices) == 0 {
		return l
	}
	l.selected = min(max(l.selected+delta, 0), len(l.devices)-1)
	return l
}

// window is the part of the list on screen: the first device shown and how
// many devices are shown.
type window struct{ first, count int }

// rowsPerDevice is two lines of a device plus the empty line after it. The
// last device needs no gap, which is why visibleWindow allows 3n-1 rows.
const rowsPerDevice = 3

// visibleWindow returns the devices to show in rows lines. When not all of
// them fit, it shows whole devices only, and centers the selected one when
// the list has room above and below it.
func visibleWindow(total, selected, rows int) window {
	if total == 0 {
		return window{}
	}
	if rowsPerDevice*total-1 <= rows {
		return window{first: 0, count: total}
	}
	count := rows / rowsPerDevice
	first := min(max(selected-count/2, 0), total-count)
	return window{first: first, count: count}
}

// listHeight is the number of lines listText draws for total devices in rows
// lines. An empty tab takes one line, for its text.
func listHeight(total, rows int) int {
	if total == 0 {
		return 1
	}
	return min(rowsPerDevice*total-1, rows)
}

// hiddenLabel tells how many devices are hidden above and below the window.
// It is empty when every device is shown.
func hiddenLabel(total int, w window, lang i18n.Language) string {
	count := func(id string, n int) string {
		return i18n.Message(lang, id, map[string]any{"Count": n})
	}
	var parts []string
	if w.first > 0 {
		parts = append(parts, count("hidden.above", w.first))
	}
	if below := total - w.first - w.count; below > 0 {
		parts = append(parts, count("hidden.below", below))
	}
	return strings.Join(parts, " · ")
}
