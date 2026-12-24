package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// status is the state of the device query. Loading is the zero value, so a
// model that has not heard from the query yet starts there.
type status int

const (
	loading status = iota
	ready
	failed
)

// updateMsg carries an update of the device watch back to Update.
type updateMsg audio.Update

// model holds only state. The terminal's size, color support and background
// arrive as messages, and so do the device updates, so nothing here is read
// synchronously.
type model struct {
	size    size
	active  audio.Direction
	theme   theme
	updates <-chan audio.Update

	status status
	// paused is set when an update failed while lists are on screen. The lists
	// stay, under a notice, until the next list arrives.
	paused bool
	err    error
	// outputs and inputs keep the selection of each tab, so it survives a
	// switch of tab, a resize and the size notice.
	outputs, inputs list
}

// New returns the initial model of the interface. It opens on Outputs and
// shows each update read from updates.
func New(updates <-chan audio.Update) tea.Model {
	return model{active: audio.Output, updates: updates}
}

// Init asks the terminal for its background color and waits for the first
// update. Both answers arrive as messages, so the screen does not wait for
// either.
func (m model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, nextUpdate(m.updates))
}

// nextUpdate waits for the next update in a command, so Update does not block.
// A closed channel ends the wait without a message.
func nextUpdate(updates <-chan audio.Update) tea.Cmd {
	return func() tea.Msg {
		update, ok := <-updates
		if !ok {
			return nil
		}
		return updateMsg(update)
	}
}

// Update records the terminal's size, color support and background, the
// device updates and keys. Each update asks for the next one. Other messages
// change nothing.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.size = size{width: msg.Width, height: msg.Height}
	case tea.ColorProfileMsg:
		// ASCII has no color, so nothing is painted with it.
		m.theme.colors = msg.Profile > colorprofile.ASCII
	case tea.BackgroundColorMsg:
		m.theme = m.theme.detected(msg.IsDark())
	case updateMsg:
		m = m.received(audio.Update(msg))
		return m, nextUpdate(m.updates)
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// received applies an update. A list replaces the lists on screen. A failure
// keeps them under a notice when they are shown, and otherwise becomes the
// failure screen.
func (m model) received(update audio.Update) model {
	if update.Err != nil {
		return m.failed(update.Err)
	}
	outputs, inputs := splitDevices(update.Devices)
	m.status, m.paused, m.err = ready, false, nil
	m.outputs, m.inputs = m.outputs.updated(outputs), m.inputs.updated(inputs)
	return m
}

func (m model) failed(err error) model {
	if m.status == ready {
		m.paused = true
		return m
	}
	m.status, m.err = failed, err
	return m
}

// splitDevices separates the devices by direction, keeping their order.
func splitDevices(devices []audio.Device) (outputs, inputs []audio.Device) {
	for _, d := range devices {
		if d.Direction == audio.Output {
			outputs = append(outputs, d)
		} else {
			inputs = append(inputs, d)
		}
	}
	return outputs, inputs
}

// handleKey quits on q and Ctrl+C, switches the theme on t and the tab on
// Tab, and moves the selection on j and k. Tab does nothing while the notice
// replaces the tabs.
func (m model) handleKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "t":
		m.theme = m.theme.toggled()
	case "tab":
		if m.size.fits() {
			m.active = other(m.active)
		}
	case "j":
		m = m.moved(1)
	case "k":
		m = m.moved(-1)
	}
	return m, nil
}

// moved moves the selection of the active tab. It does nothing while the
// devices are not listed or the notice replaces the screen.
func (m model) moved(delta int) model {
	if m.status != ready || !m.size.fits() {
		return m
	}
	return m.withList(m.active, m.listOf(m.active).moved(delta))
}

// listOf returns the list of the tab d.
func (m model) listOf(d audio.Direction) list {
	if d == audio.Output {
		return m.outputs
	}
	return m.inputs
}

// withList returns m with the list of the tab d replaced by l.
func (m model) withList(d audio.Direction, l list) model {
	if d == audio.Output {
		m.outputs = l
	} else {
		m.inputs = l
	}
	return m
}

func other(d audio.Direction) audio.Direction {
	if d == audio.Output {
		return audio.Input
	}
	return audio.Output
}
