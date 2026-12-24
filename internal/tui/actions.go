package tui

import (
	"maps"
	"strings"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// action names what the interface asked for, so a failure can say which request
// failed.
type action int

const (
	actionVolume action = iota
	actionMute
	actionUnmute
	actionDefault
	actionLoadSettings
	actionSaveLanguage
)

// actionFailure is the failure of the last action. Its err is nil when nothing
// failed.
type actionFailure struct {
	action action
	err    error
}

// titleID is the ID of the text that names the action that failed.
func (f actionFailure) titleID() string {
	switch f.action {
	case actionMute:
		return "error.mute"
	case actionUnmute:
		return "error.unmute"
	case actionDefault:
		return "error.default"
	case actionLoadSettings:
		return "error.settings"
	case actionSaveLanguage:
		return "error.save_language"
	}
	return "error.volume"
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
		parts = append(parts, m.text(m.volumeLabelID()))
	}
	if _, ok := m.muteTarget(); ok {
		parts = append(parts, m.text("action.mute"))
	}
	if _, ok := m.defaultTarget(); ok {
		parts = append(parts, m.text("action.default"))
	}
	return strings.Join(parts, " · ")
}

// volumeLabelID is the ID of the text that names the keys that change the
// volume of the active tab.
func (m model) volumeLabelID() string {
	if m.active == audio.Input {
		return "action.gain"
	}
	return "action.volume"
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
