package tui

import tea "charm.land/bubbletea/v2"

type model struct{}

// New returns the initial model of the interface.
func New() tea.Model {
	return model{}
}

func (model) Init() tea.Cmd {
	return nil
}

// Update quits on q and Ctrl+C. Other keys and resizes change nothing, so
// the program keeps running in any terminal size.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}
