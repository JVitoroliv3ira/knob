package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// model holds only state. The terminal's size, color support and background
// arrive as messages, so nothing here is read synchronously.
type model struct {
	size   size
	active audio.Direction
	theme  theme
}

// New returns the initial model of the interface. It opens on Outputs.
func New() tea.Model {
	return model{active: audio.Output}
}

// Init asks the terminal for its background color. The answer arrives as a
// message, so the screen does not wait for it.
func (model) Init() tea.Cmd {
	return tea.RequestBackgroundColor
}

// Update records the terminal's size, color support and background, and
// handles keys. Other messages change nothing.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.size = size{width: msg.Width, height: msg.Height}
	case tea.ColorProfileMsg:
		// ASCII has no color, so nothing is painted with it.
		m.theme.colors = msg.Profile > colorprofile.ASCII
	case tea.BackgroundColorMsg:
		m.theme = m.theme.detected(msg.IsDark())
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// handleKey quits on q and Ctrl+C, switches the theme on t and the tab on
// Tab. Tab does nothing while the notice replaces the tabs.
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
	}
	return m, nil
}

func other(d audio.Direction) audio.Direction {
	if d == audio.Output {
		return audio.Input
	}
	return audio.Output
}
