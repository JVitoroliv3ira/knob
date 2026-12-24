package tui

import tea "charm.land/bubbletea/v2"

// View draws the name and the quit shortcut in the alternate screen.
func (model) View() tea.View {
	v := tea.NewView(titleStyle.Render("Knob") + "\n\nq quit")
	v.AltScreen = true
	return v
}
