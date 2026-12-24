package tui

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
)

func colorProfile(p colorprofile.Profile) tea.ColorProfileMsg {
	return tea.ColorProfileMsg{Profile: p}
}

// backgroundMsg reports a terminal background that is dark or light.
func backgroundMsg(isDark bool) tea.BackgroundColorMsg {
	if isDark {
		return tea.BackgroundColorMsg{Color: color.RGBA{0x1B, 0x1A, 0x20, 0xFF}}
	}
	return tea.BackgroundColorMsg{Color: color.RGBA{0xFA, 0xF9, 0xFB, 0xFF}}
}

// hex returns c as #RRGGBB, or "" when c is nil.
func hex(c color.Color) string {
	if c == nil {
		return ""
	}
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02X%02X%02X", r>>8, g>>8, b>>8)
}

func TestViewShowsNameAndQuitShortcut(t *testing.T) {
	view := send(New(), resize(80, 24)).View()

	if !strings.Contains(view.Content, "Knob") {
		t.Errorf("view content = %q, want it to contain %q", view.Content, "Knob")
	}
	if !strings.Contains(view.Content, "q quit") {
		t.Errorf("view content = %q, want it to contain %q", view.Content, "q quit")
	}
	if !view.AltScreen {
		t.Error("view.AltScreen = false, want true")
	}
}

func TestViewColors(t *testing.T) {
	const (
		darkBG  = "#1B1A20"
		darkFG  = "#ECEAF0"
		lightBG = "#FAF9FB"
		lightFG = "#26242C"
	)
	t80 := "tab switch · t theme · q quit"
	t59 := "t theme · q quit"
	n80 := "tab switch · q quit"
	n59 := "q quit"

	tests := []struct {
		name           string
		msgs           []tea.Msg
		wantBG, wantFG string
		foot80, foot59 string
		noColor        bool
	}{
		{name: "unknown profile", foot80: n80, foot59: n59, noColor: true},
		{name: "ASCII", msgs: []tea.Msg{colorProfile(colorprofile.ASCII)}, foot80: n80, foot59: n59, noColor: true},
		{name: "ASCII with t", msgs: []tea.Msg{colorProfile(colorprofile.ASCII), key('t')}, foot80: n80, foot59: n59, noColor: true},
		{name: "TrueColor", msgs: []tea.Msg{colorProfile(colorprofile.TrueColor), backgroundMsg(true)},
			wantBG: darkBG, wantFG: darkFG, foot80: t80, foot59: t59},
		{name: "ANSI with white background", msgs: []tea.Msg{colorProfile(colorprofile.ANSI), backgroundMsg(false)},
			wantBG: lightBG, wantFG: lightFG, foot80: t80, foot59: t59},
		{name: "TrueColor with t", msgs: []tea.Msg{colorProfile(colorprofile.TrueColor), backgroundMsg(true), key('t')},
			wantBG: lightBG, wantFG: lightFG, foot80: t80, foot59: t59},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view80 := send(New(), append([]tea.Msg{resize(80, 24)}, tt.msgs...)...).View()
			view59 := send(New(), append([]tea.Msg{resize(59, 15)}, tt.msgs...)...).View()

			checkPalette(t, view80, tt.wantBG, tt.wantFG)
			checkFooter(t, "80x24", view80.Content, tt.foot80)
			checkFooter(t, "59x15", view59.Content, tt.foot59)
			if tt.noColor {
				checkNoColorSequences(t, view80.Content)
			}
		})
	}
}

// checkPalette compares the background and foreground the view asks for.
// An empty want means the terminal's own color, which is nil.
func checkPalette(t *testing.T, v tea.View, wantBG, wantFG string) {
	t.Helper()
	if got := hex(v.BackgroundColor); got != wantBG {
		t.Errorf("background = %q, want %q", got, wantBG)
	}
	if got := hex(v.ForegroundColor); got != wantFG {
		t.Errorf("foreground = %q, want %q", got, wantFG)
	}
}

// checkFooter wants the shortcut line, and no theme shortcut when the line
// leaves it out.
func checkFooter(t *testing.T, screen, content, footer string) {
	t.Helper()
	if !strings.Contains(content, footer) {
		t.Errorf("%s content = %q, want footer %q", screen, content, footer)
	}
	if !strings.Contains(footer, "t theme") && strings.Contains(content, "t theme") {
		t.Errorf("%s content = %q, want no theme shortcut", screen, content)
	}
}

// checkNoColorSequences fails when content sets a foreground or background
// color.
func checkNoColorSequences(t *testing.T, content string) {
	t.Helper()
	for _, seq := range []string{"38;", "48;"} {
		if strings.Contains(content, seq) {
			t.Errorf("content = %q, want no color sequence %q", content, seq)
		}
	}
}

func TestViewBeforeSizeIsEmpty(t *testing.T) {
	view := New().View()

	if view.Content != "" {
		t.Errorf("view content = %q, want empty before the terminal reports its size", view.Content)
	}
	if !view.AltScreen {
		t.Error("view.AltScreen = false, want true")
	}
}
