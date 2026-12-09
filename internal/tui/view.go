package tui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/JVitoroliv3ira/knob/internal/audio"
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
func deviceLevelLabel(device audio.Device) string {
	label := "Volume: "
	if device.Direction == audio.Input {
		label = "Gain: "
	}
	if device.LevelPercent == nil || math.IsNaN(*device.LevelPercent) || math.IsInf(*device.LevelPercent, 0) || *device.LevelPercent < 0 {
		return label + "unknown"
	}
	value := *device.LevelPercent
	if value == 0 {
		value = 0
	}
	return label + strconv.FormatFloat(value, 'g', 6, 64) + "%"
}

func deviceMuteLabel(muted *bool) string {
	if muted == nil {
		return "Mute unknown"
	}
	if *muted {
		return "Muted"
	}
	return "Unmuted"
}

func deviceLevelBar(level *float64) string {
	if level == nil || math.IsNaN(*level) || math.IsInf(*level, 0) || *level < 0 {
		return ""
	}
	value := math.Min(*level, 100)
	filled := int(math.Round(value / 5))
	return strings.Repeat("█", filled) + strings.Repeat("░", 20-filled)
}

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
	defaultID := m.snapshot.DefaultOutputID
	if active == 1 {
		devices = inputs
		defaultID = m.snapshot.DefaultInputID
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
	statusWidth := 21
	for index := start; index < end; index++ {
		width := max(ansi.StringWidth(deviceMuteLabel(devices[index].Muted)), ansi.StringWidth(deviceLevelLabel(devices[index])))
		statusWidth = max(statusWidth, width)
	}
	statusColumn := tabWidth - statusWidth
	if statusColumn < 0 {
		statusColumn = 0
	}
	lines := append([]string(nil), tabRows...)
	for index := start; index < end; index++ {
		device := devices[index]
		focusMarker := "  "
		if index == m.selected[active] {
			focusMarker = "❯ "
		}
		defaultMarker := ""
		if defaultID != "" && device.ID == defaultID {
			defaultMarker = "[Default] "
		}
		prefix := focusMarker + defaultMarker
		name := cleanText(device.Name)
		if compact {
			nameWidth := max(0, tabWidth-ansi.StringWidth(prefix))
			lines = append(lines, prefix+fit(name, nameWidth), fit(deviceMuteLabel(device.Muted), tabWidth), fit(deviceLevelLabel(device), tabWidth))
			continue
		}
		nameColumn := statusColumn - 2
		if nameColumn < 0 {
			nameColumn = 0
		}
		nameText := prefix + fit(name, max(0, nameColumn-ansi.StringWidth(prefix)))
		muteLabel := deviceMuteLabel(device.Muted)
		levelLabel := deviceLevelLabel(device)
		bar := deviceLevelBar(device.LevelPercent)
		lines = append(lines,
			fit(nameText, nameColumn)+strings.Repeat(" ", max(0, nameColumn-ansi.StringWidth(nameText)))+"  "+standardStatusStyle.Render(muteLabel),
			"  "+standardVolumeStyle.Render(bar)+strings.Repeat(" ", max(0, statusColumn-2-ansi.StringWidth(bar)))+standardStatusStyle.Render(levelLabel),
		)
		if index < end-1 {
			lines = append(lines, "")
		}
	}
	return strings.Join(lines, "\n")
}
