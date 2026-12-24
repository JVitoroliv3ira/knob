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

// devicesMsg carries the result of the device query back to Update.
type devicesMsg struct {
	devices []audio.Device
	err     error
}

// model holds only state. The terminal's size, color support and background
// arrive as messages, and so does the device query, so nothing here is read
// synchronously.
type model struct {
	size   size
	active audio.Direction
	theme  theme
	load   func() ([]audio.Device, error)

	status status
	err    error
	// outputs and inputs keep the selection of each tab, so it survives a
	// switch of tab, a resize and the size notice.
	outputs, inputs list
}

// New returns the initial model of the interface. It opens on Outputs, and
// queries the devices with load when it starts.
func New(load func() ([]audio.Device, error)) tea.Model {
	return model{active: audio.Output, load: load}
}

// Init asks the terminal for its background color and queries the devices.
// Both answers arrive as messages, so the screen does not wait for either.
func (m model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, queryDevices(m.load))
}

// queryDevices runs load in a command, so the query does not block Update.
func queryDevices(load func() ([]audio.Device, error)) tea.Cmd {
	return func() tea.Msg {
		devices, err := load()
		return devicesMsg{devices: devices, err: err}
	}
}

// Update records the terminal's size, color support and background, the
// device query and keys. Other messages change nothing.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.size = size{width: msg.Width, height: msg.Height}
	case tea.ColorProfileMsg:
		// ASCII has no color, so nothing is painted with it.
		m.theme.colors = msg.Profile > colorprofile.ASCII
	case tea.BackgroundColorMsg:
		m.theme = m.theme.detected(msg.IsDark())
	case devicesMsg:
		m = m.received(msg)
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// received stores the query result. Each tab gets its own devices, and selects
// its default one.
func (m model) received(msg devicesMsg) model {
	if msg.err != nil {
		m.status, m.err = failed, msg.err
		return m
	}
	outputs, inputs := splitDevices(msg.devices)
	m.status = ready
	m.outputs, m.inputs = newList(outputs), newList(inputs)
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
