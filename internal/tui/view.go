package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// View draws the screen in the alternate screen. It paints the background and
// text of the theme in use, and leaves them to the terminal without color.
func (m model) View() tea.View {
	v := tea.NewView(m.content(newStyles(m.theme)))
	v.AltScreen = true
	if m.theme.colors {
		p := m.theme.variant.palette()
		v.BackgroundColor = lipgloss.Color(p.background)
		v.ForegroundColor = lipgloss.Color(p.text)
	}
	return v
}

// content is empty until the size is known, so the notice does not show by
// mistake at startup.
func (m model) content(st styles) string {
	if !m.size.known() {
		return ""
	}
	if !m.size.fits() {
		return composeNotice(m.size, m.noticeLines(st))
	}
	return composeScreen(m.size, regions{
		name:    st.accent.Render("Knob"),
		tabs:    m.tabs(st),
		content: st.secondary.Render(placeholder(m.active)),
		footer:  st.secondary.Render(m.shortcuts()),
	})
}

func (m model) noticeLines(st styles) []string {
	return []string{
		st.accent.Render("Terminal too small"),
		st.text.Render(fmt.Sprintf("Resize to at least %d×%d", minWidth, minHeight)),
		st.text.Render(fmt.Sprintf("Current size: %d×%d", m.size.width, m.size.height)),
		"",
		st.secondary.Render(m.shortcuts()),
	}
}

// shortcuts lists only the keys that work now. Tab is hidden while the notice
// is shown, and t is hidden without color.
func (m model) shortcuts() string {
	parts := []string{}
	if m.size.fits() {
		parts = append(parts, "tab switch")
	}
	if m.theme.colors {
		parts = append(parts, "t theme")
	}
	parts = append(parts, "q quit")
	return strings.Join(parts, " · ")
}

func (m model) tabs(st styles) string {
	return tab("Outputs", m.active == audio.Output, st) + "   " + tab("Inputs", m.active == audio.Input, st)
}

// tab brackets the active label and marks it with the accent. The brackets
// keep the active tab visible without color.
func tab(label string, active bool, st styles) string {
	if active {
		return st.accent.Render("[" + label + "]")
	}
	return st.secondary.Render(label)
}

func placeholder(d audio.Direction) string {
	if d == audio.Input {
		return "Inputs will be listed here"
	}
	return "Outputs will be listed here"
}
