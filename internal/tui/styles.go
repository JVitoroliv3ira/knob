package tui

import lipgloss "charm.land/lipgloss/v2"

// styles holds the Lip Gloss styles of the screen, built from the theme in
// use. Without color, only the bold of accent remains.
type styles struct {
	accent, text, secondary lipgloss.Style
	// level fills the volume bar up to 100%, and failure marks the volume above
	// it. Both are plain without color.
	level, failure lipgloss.Style
	// gradient returns one style per step, from level to failure. It is nil
	// without color, so the bar falls back to level.
	gradient func(steps int) []lipgloss.Style
}

func newStyles(t theme) styles {
	p := t.variant.palette()
	s := styles{
		accent:    lipgloss.NewStyle().Bold(true),
		text:      lipgloss.NewStyle(),
		secondary: lipgloss.NewStyle(),
		level:     lipgloss.NewStyle(),
		failure:   lipgloss.NewStyle(),
	}
	if !t.colors {
		return s
	}
	s.accent = s.accent.Foreground(lipgloss.Color(p.accent))
	s.text = s.text.Foreground(lipgloss.Color(p.text))
	s.secondary = s.secondary.Foreground(lipgloss.Color(p.secondary))
	s.level = s.level.Foreground(lipgloss.Color(p.level))
	s.failure = s.failure.Foreground(lipgloss.Color(p.failure))
	s.gradient = func(steps int) []lipgloss.Style {
		colors := lipgloss.Blend1D(steps, lipgloss.Color(p.level), lipgloss.Color(p.failure))
		styles := make([]lipgloss.Style, len(colors))
		for i, c := range colors {
			styles[i] = lipgloss.NewStyle().Foreground(c)
		}
		return styles
	}
	return s
}
