package tui

import (
	"fmt"
	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"unicode"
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
func fit(s string, w int) string {
	if w < 1 {
		return ""
	}
	if ansi.StringWidth(s) <= w {
		return s
	}
	if w == 1 {
		return "…"
	}
	return ansi.Truncate(s, w-1, "…")
}
func render(backend string, outputs, inputs []audio.Device, tab int, selected [2]int, loading bool, failure error) string {
	return renderSized(backend, outputs, inputs, tab, selected, loading, failure, 80, 24, 0)
}
func renderSized(backend string, outputs, inputs []audio.Device, tab int, selected [2]int, loading bool, failure error, width, height, offset int) string {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	if backend == "" {
		backend = "Backend unavailable"
	}
	backend = cleanText(backend)
	lines := []string{"knob", backend}
	if loading {
		lines = append(lines, "Loading audio devices…")
	} else if failure != nil {
		lines = append(lines, "Discovery failed: "+cleanText(failure.Error()))
	} else {
		lines = append(lines, fmt.Sprintf("[ Outputs (%d) ]   Inputs (%d)", len(outputs), len(inputs)))
		if tab == 1 {
			lines[len(lines)-1] = fmt.Sprintf("Outputs (%d)   [ Inputs (%d) ]", len(outputs), len(inputs))
		}
		devices := outputs
		if tab == 1 {
			devices = inputs
		}
		if len(devices) == 0 {
			if tab == 0 {
				lines = append(lines, "No output devices")
			} else {
				lines = append(lines, "No input devices")
			}
		} else {
			compact := width < 32
			per := 2
			if compact {
				per = 3
			}
			fixed := len(lines) + 1
			avail := height - fixed
			if avail < per {
				per = 1
			}
			if avail < 1 {
				avail = 1
			}
			capacity := avail / per
			if capacity < 1 {
				capacity = 1
			}
			start := selected[tab] - capacity/2
			if start < 0 {
				start = 0
			}
			if start+capacity > len(devices) {
				start = len(devices) - capacity
			}
			if start < 0 {
				start = 0
			}
			end := start + capacity
			if end > len(devices) {
				end = len(devices)
			}
			for i := start; i < end; i++ {
				d := cleanText(devices[i].Name)
				marker := "  "
				if i == selected[tab] {
					marker = "❯ "
				}
				if width >= 32 {
					lines = append(lines, fit(marker+d, width)+"    Unmuted (example)", "  ██████████░░░░░░░░░░    50% (example)")
				} else if width >= 9 {
					lines = append(lines, fit(marker+d, width), fit("Unmuted (example)", width), fit("50% (example)", width))
				} else {
					lines = append(lines, fit(marker+d, width), fit("50% (example)", width))
				}
			}
		}
		lines = append(lines, "j/k Navigate    Tab Switch    q Quit")
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	for i := range lines {
		lines[i] = fit(lines[i], width)
	}
	return strings.Join(lines, "\n")
}
