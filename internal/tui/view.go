package tui

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

const (
	compactDeviceRows  = 3
	standardDeviceRows = 2
	standardRowGap     = 1
)

func cleanText(s string) string {
	s = ansi.Strip(s)
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

func fit(s string, width int) string {
	if width < 1 {
		return ""
	}
	if ansi.StringWidth(s) <= width {
		return s
	}
	return ansi.Truncate(s, width, "…")
}

func renderView(m model) string {
	l := layoutFor(m.width, m.height)
	if l.tooSmall() {
		return renderFrame(l, "", "", "")
	}
	backend := cleanText(m.snapshot.BackendLabel)
	if backend == "" && !m.loading && m.failure == nil {
		backend = "Backend unavailable"
	}
	header := wordmarkStyle.Padding(0, 1).Render("Knob")
	shortcuts := "j/k Navigate   Tab Switch   q / Ctrl+C Quit"
	if l.width < standardBreakpoint {
		shortcuts = "j/k Move · Tab · q Quit"
	}
	if m.loading || m.failure != nil {
		shortcuts = "q / Ctrl+C Quit"
	}
	footer := renderFooter(l, shortcuts, backend)
	body := ""
	if m.loading {
		body = "Loading audio devices…"
	} else if m.failure != nil {
		body = "Discovery failed: " + cleanText(m.failure.Error())
	} else {
		body = renderListing(m, l, l.bodyRows(header, footer))
	}
	return renderFrame(l, header, body, footer)
}

func renderFooter(l frameLayout, shortcuts, backend string) string {
	shortcutsWidth := ansi.StringWidth(shortcuts)
	shortcutStart := (l.width - shortcutsWidth) / 2
	centeredShortcuts := strings.Repeat(" ", max(0, shortcutStart)) + shortcuts
	if backend == "" {
		return centeredShortcuts
	}
	badgeText := fit(backend, l.width-2)
	badge := backendBadgeStyle.Render(badgeText)
	badgeWidth := ansi.StringWidth(badge)
	if badgeWidth < shortcutStart {
		return badge + strings.Repeat(" ", shortcutStart-badgeWidth) + shortcuts
	}
	return badge + "\n" + centeredShortcuts
}

// renderListing renders the tabs and the visible device window without mutating the model.
func renderListing(m model, l frameLayout, rows int) string {
	outputs, inputs := m.outputs, m.inputs
	tabWidth := l.panelWidth
	active := m.tab
	compact := l.width < standardBreakpoint
	var tabs []string
	if active == 0 {
		tabs = []string{fmt.Sprintf("[Outputs (%d)]", len(outputs)), fmt.Sprintf("Inputs (%d)", len(inputs))}
	} else {
		tabs = []string{fmt.Sprintf("Outputs (%d)", len(outputs)), fmt.Sprintf("[Inputs (%d)]", len(inputs))}
	}
	separator := "   "
	tabLine := tabs[0] + separator + tabs[1]
	tabRows := []string{tabLine}
	if compact && ansi.StringWidth(tabLine) > tabWidth {
		tabRows = tabs
	}
	devices := outputs
	if active == 1 {
		devices = inputs
	}
	if len(devices) == 0 {
		message := "No output devices"
		if active == 1 {
			message = "No input devices"
		}
		return strings.Join(append(tabRows, message), "\n")
	}

	available := rows - len(tabRows)
	capacity := 1
	if compact {
		capacity = available / compactDeviceRows
	} else {
		capacity = (available + standardRowGap) / (standardDeviceRows + standardRowGap)
	}
	if capacity < 1 {
		capacity = 1
	}
	if capacity > len(devices) {
		capacity = len(devices)
	}
	start := m.selected[active] - capacity/2
	if start < 0 {
		start = 0
	}
	if start+capacity > len(devices) {
		start = len(devices) - capacity
	}
	end := start + capacity
	lines := append([]string(nil), tabRows...)
	for index := start; index < end; index++ {
		device := devices[index]
		marker := "  "
		if index == m.selected[active] {
			marker = "❯ "
		}
		name := cleanText(device.Name)
		if compact {
			nameWidth := tabWidth - ansi.StringWidth(marker)
			lines = append(lines, marker+fit(name, nameWidth), fit("Unmuted (example)", tabWidth), fit("50% (example)", tabWidth))
			continue
		}
		statusWidth := ansi.StringWidth("Unmuted (example)")
		statusColumn := tabWidth - statusWidth
		nameColumn := statusColumn - 2
		nameText := fit(marker+name, nameColumn)
		lines = append(lines,
			nameText+strings.Repeat(" ", max(0, nameColumn-ansi.StringWidth(nameText)))+"  "+standardStatusStyle.Render("Unmuted (example)"),
			"  "+standardVolumeStyle.Render("██████████░░░░░░░░░░")+strings.Repeat(" ", max(0, statusColumn-22))+standardStatusStyle.Render("50% (example)"),
		)
		if index < end-1 {
			lines = append(lines, "")
		}
	}
	return strings.Join(lines, "\n")
}
