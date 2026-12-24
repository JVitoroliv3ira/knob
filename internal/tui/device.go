package tui

import (
	"fmt"
	"strings"
	"unicode"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

const (
	selectedMark = "❯ "
	plainMark    = "  "
	// indent aligns the volume line under the name.
	indent = "  "
	// nameGap is the least space between a name and its state.
	nameGap = 2
	// volumeFixed is the width of the volume line outside the bar: the indent,
	// the gap before the percentage, and the percentage itself.
	volumeFixed = len(indent) + len(barGap) + pctWidth
	// pctWidth fits "108%" right-aligned.
	pctWidth = 5
	barGap   = "  "
	barFull  = "█"
	barEmpty = "░"
)

// cleanText keeps a system string from breaking the screen: escape sequences
// are removed, other control characters become spaces, and bidi controls are
// dropped so they cannot reverse the line.
func cleanText(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case isBidiControl(r):
			return -1
		case unicode.IsControl(r):
			return ' '
		}
		return r
	}, ansi.Strip(s))
}

// isBidiControl reports the characters that change the direction of text
// without showing anything.
func isBidiControl(r rune) bool {
	switch {
	case r == 0x061C, r == 0x200E, r == 0x200F:
		return true
	case r >= 0x202A && r <= 0x202E:
		return true
	case r >= 0x2066 && r <= 0x2069:
		return true
	}
	return false
}

// deviceState joins the default and mute flags. An unknown flag says so
// instead of hiding.
func deviceState(d audio.Device, lang i18n.Language) string {
	parts := []string{
		flagText(d.Default, i18n.Message(lang, "state.default", nil), i18n.Message(lang, "state.default_unknown", nil)),
		flagText(d.Muted, i18n.Message(lang, "state.muted", nil), i18n.Message(lang, "state.mute_unknown", nil)),
	}
	var shown []string
	for _, p := range parts {
		if p != "" {
			shown = append(shown, p)
		}
	}
	return strings.Join(shown, " · ")
}

// flagText is the text of one flag: its label when set, empty when cleared,
// and the unknown text when the value could not be read.
func flagText(v *bool, label, unknownText string) string {
	switch {
	case v == nil:
		return unknownText
	case *v:
		return label
	}
	return ""
}

// filledCells is the number of filled cells of a bar of width cells. It rounds
// to the nearest cell, but a volume between 1 and 99 always shows at least one
// filled cell and leaves one empty, so the bar never looks full or empty by
// mistake.
func filledCells(volume, width int) int {
	switch {
	case volume <= 0:
		return 0
	case volume >= 100:
		return width
	}
	cells := (volume*width*2 + 100) / 200
	return min(max(cells, 1), width-1)
}

// renderBar draws the volume as filled and empty cells. Above 100% the filled
// cells blend from level to failure. A muted device uses secondary at any
// volume, because its real level is not the one being heard.
func renderBar(volume int, muted bool, width int, st styles) string {
	filled := filledCells(volume, width)
	bar := filledBar(volume, muted, filled, st)
	if empty := width - filled; empty > 0 {
		bar += st.secondary.Render(strings.Repeat(barEmpty, empty))
	}
	return bar
}

func filledBar(volume int, muted bool, n int, st styles) string {
	switch {
	case muted:
		return st.secondary.Render(strings.Repeat(barFull, n))
	case volume <= 100 || st.gradient == nil:
		return st.level.Render(strings.Repeat(barFull, n))
	}
	var b strings.Builder
	for _, cell := range st.gradient(n) {
		b.WriteString(cell.Render(barFull))
	}
	return b.String()
}

// renderDevice returns the two lines of a device: the name with its state on
// the right, then the volume bar with its percentage. The name is cut with …
// when it does not fit beside the state.
func renderDevice(d audio.Device, selected bool, width int, lang i18n.Language, st styles) []string {
	mark, nameStyle := plainMark, st.text
	if selected {
		mark, nameStyle = selectedMark, st.accent
	}

	state := deviceState(d, lang)
	stateWidth := lipgloss.Width(state)
	name := ansi.Truncate(cleanText(d.Name), max(0, width-lipgloss.Width(mark)-nameGap-stateWidth), "…")
	gap := width - lipgloss.Width(mark) - lipgloss.Width(name) - stateWidth

	first := mark + nameStyle.Render(name) + strings.Repeat(" ", gap) + st.secondary.Render(state)
	return []string{first, renderVolume(d, width, lang, st)}
}

// renderVolume is the second line: the bar and the percentage, or the word
// unknown where a volume could not be read.
func renderVolume(d audio.Device, width int, lang i18n.Language, st styles) string {
	if d.Volume == nil {
		unknown := i18n.Message(lang, "volume.unknown", nil)
		return indent + st.secondary.Render(unknown) + strings.Repeat(" ", width-len(indent)-lipgloss.Width(unknown))
	}
	volume := *d.Volume
	muted := d.Muted != nil && *d.Muted
	pct := fmt.Sprintf("%*s", pctWidth, fmt.Sprintf("%d%%", volume))
	bar := renderBar(volume, muted, width-volumeFixed, st)
	return indent + bar + barGap + st.secondary.Render(pct)
}
