package tui

import (
	"maps"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

const (
	// maxVolume is the highest volume the interface asks for. A volume above
	// it, set by another program, can still be lowered.
	maxVolume = 150
	// volumeStep is the change of one key press, in percentage points.
	volumeStep = 5
	// confirmWait is how long a change waits, after its command ends, for the
	// system to show the new volume. A device that ignores the change must not
	// block the keys.
	confirmWait = time.Second
)

// fitDelta returns the part of delta that keeps volume within 0 and maxVolume.
// A volume already above maxVolume can go down but not up.
func fitDelta(volume, delta int) int {
	if delta > 0 {
		ceiling := max(volume, maxVolume)
		return min(delta, ceiling-volume)
	}
	return max(delta, -volume)
}

// volumeChange is a volume change in progress. Its points are sent in batches:
// one command at a time per device, and the points pressed meanwhile wait in
// pending.
type volumeChange struct {
	seq      int  // tells this command from an older one
	from     int  // confirmed volume when the command was sent
	target   int  // volume expected once every key press is applied
	pending  int  // points asked for but not sent yet
	returned bool // the command ended and its confirmation is missing
}

// pressed applies one key press of step points. The limits are checked
// against target, so the order of the presses counts: at the ceiling, l adds
// nothing, and an h right after lowers the volume at once.
func (c volumeChange) pressed(step int) volumeChange {
	delta := fitDelta(c.target, step)
	c.target += delta
	c.pending += delta
	return c
}

// volumeDoneMsg reports the end of the command of a change.
type volumeDoneMsg struct {
	id  string
	seq int
	err error
}

// volumeExpiredMsg reports that confirmWait passed after a command ended.
type volumeExpiredMsg struct {
	id  string
	seq int
}

// volumeTarget returns the selected device when h and l work on it now: the
// list is shown, updates are not paused, and the volume is known.
func (m model) volumeTarget() (audio.Device, bool) {
	d, ok := m.selectedDevice()
	if !ok || d.Volume == nil || m.status != ready || m.paused || !m.size.fits() {
		return audio.Device{}, false
	}
	return d, true
}

// pressVolume handles h and l on the selected device. A press with no change
// in progress starts one at once. A press during a change only adds to its
// pending points, which are sent once the system confirms the volume.
func (m model) pressVolume(delta int) (tea.Model, tea.Cmd) {
	d, ok := m.volumeTarget()
	if !ok {
		return m, nil
	}
	c, changing := m.volumes[d.ID]
	if !changing {
		c = volumeChange{from: *d.Volume, target: *d.Volume}
	}
	c = c.pressed(delta)
	if changing {
		return m.withVolume(d.ID, c), nil
	}
	if c.pending == 0 {
		return m, nil
	}
	return m.send(d.ID, c.pending, *d.Volume)
}

// send starts the command for pending points of a device, from the volume the
// system shows. The limits apply to that volume, so points that no longer fit
// are dropped. When nothing is left, the change ends.
func (m model) send(id string, pending, confirmed int) (model, tea.Cmd) {
	delta := fitDelta(confirmed, pending)
	if delta == 0 {
		return m.withoutVolume(id), nil
	}
	m.volumeSeq++
	c := volumeChange{seq: m.volumeSeq, from: confirmed, target: confirmed + delta}
	return m.withVolume(id, c), m.changeVolume(id, delta, c.seq)
}

// changeVolume runs the change in a command, so Update does not wait for the
// system. The answer comes back as a volumeDoneMsg.
func (m model) changeVolume(id string, delta, seq int) tea.Cmd {
	change := m.actions.ChangeVolume
	return func() tea.Msg {
		return volumeDoneMsg{id: id, seq: seq, err: change(id, delta)}
	}
}

// volumeDone handles the end of a command. A failure ends the change and shows
// its cause. Otherwise the change waits for the system to show the new volume.
func (m model) volumeDone(msg volumeDoneMsg) (model, tea.Cmd) {
	c, ok := m.volumes[msg.id]
	if !ok || c.seq != msg.seq {
		return m, nil
	}
	if msg.err != nil {
		m = m.withoutVolume(msg.id)
		m.actionErr = msg.err
		return m, nil
	}
	c.returned = true
	return m.withVolume(msg.id, c).settle(msg.id)
}

// settle acts on a change whose command has ended. When the system already
// shows a new volume, the points left are sent. Otherwise the change waits
// confirmWait for it.
func (m model) settle(id string) (model, tea.Cmd) {
	volume, ok := m.shownVolume(id)
	if !ok {
		return m.withoutVolume(id), nil
	}
	c := m.volumes[id]
	if volume != c.from {
		return m.send(id, c.pending, volume)
	}
	return m, expireAfter(id, c.seq)
}

// volumeExpired sends the points left when the system did not confirm the
// change in time. A message of an earlier command is ignored.
func (m model) volumeExpired(msg volumeExpiredMsg) (model, tea.Cmd) {
	c, ok := m.volumes[msg.id]
	if !ok || c.seq != msg.seq || !c.returned {
		return m, nil
	}
	volume, ok := m.shownVolume(msg.id)
	if !ok {
		return m.withoutVolume(msg.id), nil
	}
	return m.send(msg.id, c.pending, volume)
}

// settleAll applies a new list to the changes in progress, in order of device
// ID. A change whose device is gone, or has no known volume, ends. A change
// whose command has ended goes on when the volume differs from the one it
// started from.
func (m model) settleAll() (model, tea.Cmd) {
	var cmds []tea.Cmd
	for _, id := range slices.Sorted(maps.Keys(m.volumes)) {
		c := m.volumes[id]
		volume, ok := m.shownVolume(id)
		var cmd tea.Cmd
		switch {
		case !ok:
			m = m.withoutVolume(id)
		case c.returned && volume != c.from:
			m, cmd = m.send(id, c.pending, volume)
		}
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

// expireAfter sends a volumeExpiredMsg once confirmWait has passed.
func expireAfter(id string, seq int) tea.Cmd {
	return tea.Tick(confirmWait, func(time.Time) tea.Msg {
		return volumeExpiredMsg{id: id, seq: seq}
	})
}

// withVolume returns m with the change of a device replaced by c. It copies
// the map, so a model kept from before is not changed.
func (m model) withVolume(id string, c volumeChange) model {
	volumes := maps.Clone(m.volumes)
	if volumes == nil {
		volumes = map[string]volumeChange{}
	}
	volumes[id] = c
	m.volumes = volumes
	return m
}

// withoutVolume returns m without the change of a device.
func (m model) withoutVolume(id string) model {
	volumes := maps.Clone(m.volumes)
	delete(volumes, id)
	m.volumes = volumes
	return m
}

// shownVolume returns the volume the list shows for a device. It reports false
// when the device is gone or its volume is unknown.
func (m model) shownVolume(id string) (int, bool) {
	d, ok := m.deviceByID(id)
	if !ok || d.Volume == nil {
		return 0, false
	}
	return *d.Volume, true
}

// deviceByID finds a device in either tab.
func (m model) deviceByID(id string) (audio.Device, bool) {
	for _, l := range []list{m.outputs, m.inputs} {
		for _, d := range l.devices {
			if d.ID == id {
				return d, true
			}
		}
	}
	return audio.Device{}, false
}

// actionsText names the keys that change the selected device now, and is
// empty when none of them works.
func (m model) actionsText() string {
	if _, ok := m.volumeTarget(); !ok {
		return ""
	}
	if m.active == audio.Input {
		return "h/l gain"
	}
	return "h/l volume"
}
