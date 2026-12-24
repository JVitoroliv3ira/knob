package tui

import (
	"maps"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// muteChange is a mute change in progress. Each press inverts wanted, and the
// state after the last press is the one that gets sent.
type muteChange struct {
	seq      int  // tells this command from an older one
	sent     bool // state asked by the last command
	wanted   bool // state after every key press
	returned bool // the command ended and its confirmation is missing
}

// muteDoneMsg reports the end of the command of a mute change.
type muteDoneMsg struct {
	id  string
	seq int
	err error
}

// muteExpiredMsg reports that confirmWait passed after a command ended.
type muteExpiredMsg struct {
	id  string
	seq int
}

// muteTarget returns the selected device when m works on it now: the device
// is listed and its mute state is known.
func (m model) muteTarget() (audio.Device, bool) {
	d, ok := m.selectedReady()
	return d, ok && d.Muted != nil
}

// pressMute handles m on the selected device. Without a change in progress, it
// asks for the state opposite to the one on screen. During a change, it inverts
// the state wanted, and a change that already ended its command sends the new
// state at once.
func (m model) pressMute() (tea.Model, tea.Cmd) {
	d, ok := m.muteTarget()
	if !ok {
		return m, nil
	}
	c, changing := m.mutes[d.ID]
	if !changing {
		return m.sendMute(d.ID, !*d.Muted)
	}
	c.wanted = !c.wanted
	if c.returned {
		return m.sendMute(d.ID, c.wanted)
	}
	return m.withMute(d.ID, c), nil
}

// sendMute starts the command that sets the state of a device.
func (m model) sendMute(id string, muted bool) (model, tea.Cmd) {
	m.commandSeq++
	c := muteChange{seq: m.commandSeq, sent: muted, wanted: muted}
	return m.withMute(id, c), m.setMute(id, muted, c.seq)
}

// setMute runs the change in a command, so Update does not wait for the system.
func (m model) setMute(id string, muted bool, seq int) tea.Cmd {
	set := m.actions.SetMuted
	return func() tea.Msg {
		return muteDoneMsg{id: id, seq: seq, err: set(id, muted)}
	}
}

// muteDone handles the end of a command. A failure ends the change and shows
// its cause. A state pressed after the command was sent goes out at once.
// Otherwise the change ends when the system shows the state sent, or waits
// confirmWait for it.
func (m model) muteDone(msg muteDoneMsg) (model, tea.Cmd) {
	c, ok := m.mutes[msg.id]
	if !ok || c.seq != msg.seq {
		return m, nil
	}
	if msg.err != nil {
		m = m.withoutMute(msg.id)
		m.actionErr = actionFailure{action: muteAction(c.sent), err: msg.err}
		return m, nil
	}
	if c.wanted != c.sent {
		return m.sendMute(msg.id, c.wanted)
	}
	shown, known := m.shownMuted(msg.id)
	if !known || shown == c.sent {
		return m.withoutMute(msg.id), nil
	}
	c.returned = true
	return m.withMute(msg.id, c), expireAfter(muteExpiredMsg{id: msg.id, seq: c.seq})
}

// muteExpired ends a change whose command ended and whose confirmation did not
// come in time. A message of an earlier command is ignored.
func (m model) muteExpired(msg muteExpiredMsg) (model, tea.Cmd) {
	c, ok := m.mutes[msg.id]
	if !ok || c.seq != msg.seq || !c.returned {
		return m, nil
	}
	return m.withoutMute(msg.id), nil
}

// settleMutes applies a new list to the mute changes in progress, in order of
// device ID. A change ends when its device is gone or its mute state is
// unknown, and when its command has ended and the system shows the state sent.
func (m model) settleMutes() model {
	for _, id := range slices.Sorted(maps.Keys(m.mutes)) {
		c := m.mutes[id]
		shown, known := m.shownMuted(id)
		if !known || (c.returned && shown == c.sent) {
			m = m.withoutMute(id)
		}
	}
	return m
}

// shownMuted returns the mute state the list shows for a device. It reports
// false when the device is gone or its state is unknown.
func (m model) shownMuted(id string) (bool, bool) {
	d, ok := m.deviceByID(id)
	if !ok || d.Muted == nil {
		return false, false
	}
	return *d.Muted, true
}

// withMute returns m with the mute change of a device replaced by c.
func (m model) withMute(id string, c muteChange) model {
	m.mutes = withEntry(m.mutes, id, c)
	return m
}

// withoutMute returns m without the mute change of a device.
func (m model) withoutMute(id string) model {
	m.mutes = withoutEntry(m.mutes, id)
	return m
}
