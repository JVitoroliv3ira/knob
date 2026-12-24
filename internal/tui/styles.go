package tui

import lipgloss "charm.land/lipgloss/v2"

// styles holds the Lip Gloss styles of the screen, built from the theme in
// use. Without color, only the bold of accent remains.
type styles struct{ accent, text, secondary lipgloss.Style }

func newStyles(t theme) styles {
	p := t.variant.palette()
	s := styles{
		accent:    lipgloss.NewStyle().Bold(true),
		text:      lipgloss.NewStyle(),
		secondary: lipgloss.NewStyle(),
	}
	if !t.colors {
		return s
	}
	s.accent = s.accent.Foreground(lipgloss.Color(p.accent))
	s.text = s.text.Foreground(lipgloss.Color(p.text))
	s.secondary = s.secondary.Foreground(lipgloss.Color(p.secondary))
	return s
}
