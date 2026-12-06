package tui

import "github.com/charmbracelet/lipgloss"

const standardBreakpoint = 48

var (
	wordmarkStyle       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	standardStatusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	standardVolumeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	backendBadgeStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("205")).Padding(0, 1)
)
