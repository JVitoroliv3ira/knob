package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// defaultDoneMsg reports the end of the command that makes a device the
// default of its direction.
type defaultDoneMsg struct {
	direction audio.Direction
	seq       int
	err       error
}

// defaultExpiredMsg reports that confirmWait passed after a command ended.
type defaultExpiredMsg struct {
	direction audio.Direction
	seq       int
}

// defaultTarget returns the selected device when d would change the default
// now. A change in progress decides it, because the device it wants is the one
// the screen should show: a press for that device does nothing.
func (m model) defaultTarget() (audio.Device, bool) {
	d, ok := m.selectedReady()
	if !ok {
		return audio.Device{}, false
	}
	if r, changing := m.defaults[d.Direction]; changing {
		return d, r.wanted != d.ID
	}
	return d, d.Default == nil || !*d.Default
}

// pressDefault handles d on the selected device, when defaultTarget allows it.
// A change that already ended its command sends the new device at once.
func (m model) pressDefault() (tea.Model, tea.Cmd) {
	d, ok := m.defaultTarget()
	if !ok {
		return m, nil
	}
	r, changing := m.defaults[d.Direction]
	if !changing || r.returned {
		return m.sendDefault(d.Direction, d.ID)
	}
	r.wanted = d.ID
	return m.withDefault(d.Direction, r), nil
}

// sendDefault starts the command that makes a device the default of its
// direction.
func (m model) sendDefault(direction audio.Direction, id string) (model, tea.Cmd) {
	m.commandSeq++
	r := request[string]{seq: m.commandSeq, sent: id, wanted: id}
	return m.withDefault(direction, r), m.setDefault(direction, id, r.seq)
}

// setDefault runs the change in a command, so Update does not wait for the
// system.
func (m model) setDefault(direction audio.Direction, id string, seq int) tea.Cmd {
	set := m.actions.SetDefault
	return func() tea.Msg {
		return defaultDoneMsg{direction: direction, seq: seq, err: set(id)}
	}
}

// defaultDone handles the end of a command. A failure ends the change and
// shows its cause. A device pressed after the command was sent goes out at
// once. Otherwise the change ends when the system marks the device sent as the
// default, or waits confirmWait for it. A system that keeps another default
// ends by that wait, which is not a failure.
func (m model) defaultDone(msg defaultDoneMsg) (model, tea.Cmd) {
	r, ok := m.defaults[msg.direction]
	if !ok || r.seq != msg.seq {
		return m, nil
	}
	if msg.err != nil {
		m = m.withoutDefault(msg.direction)
		m.actionErr = actionFailure{action: actionDefault, err: msg.err}
		return m, nil
	}
	if r.changed() {
		return m.sendDefault(msg.direction, r.wanted)
	}
	if r.confirmed(m.shownDefault(msg.direction)) {
		return m.withoutDefault(msg.direction), nil
	}
	r.returned = true
	return m.withDefault(msg.direction, r), expireAfter(defaultExpiredMsg{direction: msg.direction, seq: r.seq})
}

// defaultExpired ends a change whose command ended and whose confirmation did
// not come in time. A message of an earlier command is ignored.
func (m model) defaultExpired(msg defaultExpiredMsg) (model, tea.Cmd) {
	r, ok := m.defaults[msg.direction]
	if !ok || r.seq != msg.seq || !r.returned {
		return m, nil
	}
	return m.withoutDefault(msg.direction), nil
}

// settleDefaults applies a new list to the default changes in progress, one
// per direction. A device wanted but dropped by the list is discarded, and the
// device sent stands. A change ends when its device sent is gone and nothing
// else is wanted, and when its command has ended and the list marks the device
// sent as the default.
func (m model) settleDefaults() model {
	for _, direction := range []audio.Direction{audio.Output, audio.Input} {
		r, ok := m.defaults[direction]
		if !ok {
			continue
		}
		if _, known := m.deviceByID(r.wanted); !known {
			r.wanted = r.sent
		}
		_, sentKnown := m.deviceByID(r.sent)
		switch {
		case !sentKnown && !r.changed():
			m = m.withoutDefault(direction)
		case r.returned && r.confirmed(m.shownDefault(direction)):
			m = m.withoutDefault(direction)
		default:
			m = m.withDefault(direction, r)
		}
	}
	return m
}

// shownDefault returns the ID of the device the list marks as the default of a
// direction. It is empty when the list marks none.
func (m model) shownDefault(direction audio.Direction) string {
	for _, d := range m.listOf(direction).devices {
		if d.Default != nil && *d.Default {
			return d.ID
		}
	}
	return ""
}

// withDefault returns m with the default change of a direction replaced by r.
func (m model) withDefault(direction audio.Direction, r request[string]) model {
	m.defaults = withEntry(m.defaults, direction, r)
	return m
}

// withoutDefault returns m without the default change of a direction.
func (m model) withoutDefault(direction audio.Direction) model {
	m.defaults = withoutEntry(m.defaults, direction)
	return m
}
