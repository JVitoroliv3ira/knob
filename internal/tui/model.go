package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct{}

var titleStyle = lipgloss.NewStyle().Bold(true)

func New() tea.Model {
	return model{}
}

func (model) Init() tea.Cmd {
	return nil
}

func (m model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := message.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if key.Type == tea.KeyCtrlC || (key.Type == tea.KeyRunes && len(key.Runes) == 1 && key.Runes[0] == 'q') {
		return m, tea.Quit
	}

	return m, nil
}

func (model) View() string {
	return titleStyle.Render("Knob")
}
