package tui

import (
	"maps"
	"strings"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// action names a change the interface asks the audio system for, so a failure
// can say which one failed.
type action int

const (
	actionVolume action = iota
	actionMute
	actionUnmute
	actionDefault
)

// actionFailure is the failure of the last change. Its err is nil when no
// change failed.
type actionFailure struct {
	action action
	err    error
}

// title names the change that failed, the way the notice shows it.
func (f actionFailure) title() string {
	switch f.action {
	case actionMute:
		return "Could not mute"
	case actionUnmute:
		return "Could not unmute"
	case actionDefault:
		return "Could not set default"
	}
	return "Could not change volume"
}

// muteAction returns the action that sets the mute state to muted.
func muteAction(muted bool) action {
	if muted {
		return actionMute
	}
	return actionUnmute
}

// actionsText names the keys that work on the selected device now, joined by
// " · ". Each key is listed on its own, so an unknown volume does not hide the
// mute, and the other way round.
func (m model) actionsText() string {
	var parts []string
	if _, ok := m.volumeTarget(); ok {
		parts = append(parts, m.volumeLabel())
	}
	if _, ok := m.muteTarget(); ok {
		parts = append(parts, "m mute")
	}
	if _, ok := m.defaultTarget(); ok {
		parts = append(parts, "d default")
	}
	return strings.Join(parts, " · ")
}

// volumeLabel names the key that changes the volume of the active tab.
func (m model) volumeLabel() string {
	if m.active == audio.Input {
		return "h/l gain"
	}
	return "h/l volume"
}

// withEntry returns a copy of entries with key set to value. The copy leaves
// the map of a model kept from before unchanged.
func withEntry[K comparable, V any](entries map[K]V, key K, value V) map[K]V {
	next := maps.Clone(entries)
	if next == nil {
		next = map[K]V{}
	}
	next[key] = value
	return next
}

// withoutEntry returns a copy of entries without key.
func withoutEntry[K comparable, V any](entries map[K]V, key K) map[K]V {
	next := maps.Clone(entries)
	delete(next, key)
	return next
}
