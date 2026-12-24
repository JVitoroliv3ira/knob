package tui

import (
	"errors"
	"fmt"
	"image/color"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/JVitoroliv3ira/knob/internal/audio"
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
	view := send(New(noUpdates, Actions{}), resize(80, 24)).View()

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
	t80 := "tab switch · t theme · i idiom · q quit"
	t59 := "t theme · i idiom · q quit"
	n80 := "tab switch · i idiom · q quit"
	n59 := "i idiom · q quit"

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
			view80 := send(New(noUpdates, Actions{}), append([]tea.Msg{resize(80, 24)}, tt.msgs...)...).View()
			view59 := send(New(noUpdates, Actions{}), append([]tea.Msg{resize(59, 15)}, tt.msgs...)...).View()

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
	view := New(noUpdates, Actions{}).View()

	if view.Content != "" {
		t.Errorf("view content = %q, want empty before the terminal reports its size", view.Content)
	}
	if !view.AltScreen {
		t.Error("view.AltScreen = false, want true")
	}
}

// screenLines splits the content of a screen into its rows.
func screenLines(content string) []string {
	return strings.Split(ansi.Strip(content), "\n")
}

// tabsLine returns the row of the tabs, counted from 1. The brackets of the
// active tab identify it.
func tabsLine(t *testing.T, content string) int {
	t.Helper()
	for i, line := range screenLines(content) {
		if strings.Contains(line, "[") {
			return i + 1
		}
	}
	t.Fatalf("content = %q, want a row with the tabs", ansi.Strip(content))
	return 0
}

// numberedOutputs returns n outputs named Out 1 to Out n.
func numberedOutputs(n int) []audio.Device {
	var devices []audio.Device
	for i := 1; i <= n; i++ {
		devices = append(devices, output(fmt.Sprintf("Out %d", i), false))
	}
	return devices
}

func TestBlockIsCentered(t *testing.T) {
	devices := func(d ...audio.Device) tea.Msg { return updateMsg{Devices: d} }
	three := devices(output("Out 1", true), output("Out 2", false), input("Mic", true))

	tests := []struct {
		name string
		msgs []tea.Msg
		want int
	}{
		{name: "two outputs and one input at 80x24", msgs: []tea.Msg{resize(80, 24), three}, want: 9},
		{name: "two outputs and one input at 120x40", msgs: []tea.Msg{resize(120, 40), three}, want: 17},
		{name: "loading", msgs: []tea.Msg{resize(80, 24)}, want: 11},
		{name: "failure", msgs: []tea.Msg{resize(80, 24), updateMsg{Err: errors.New("boom")}}, want: 10},
		{name: "one device at 60x15", msgs: []tea.Msg{resize(60, 15), devices(numberedOutputs(1)...)}, want: 6},
		{name: "three devices fill 60x15", msgs: []tea.Msg{resize(60, 15), devices(numberedOutputs(3)...)}, want: 3},
		{name: "scrolling list fills 60x15", msgs: []tea.Msg{resize(60, 15), devices(numberedOutputs(8)...)}, want: 3},
		{name: "both tabs empty", msgs: []tea.Msg{resize(80, 24), devices()}, want: 11},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := send(New(noUpdates, Actions{}), tt.msgs...).View().Content
			if got := tabsLine(t, content); got != tt.want {
				t.Errorf("tabs on line %d, want %d", got, tt.want)
			}
		})
	}
}

func TestBlockStaysInPlace(t *testing.T) {
	list := func(outputs, inputs int) tea.Msg {
		devices := numberedOutputs(outputs)
		for i := 1; i <= inputs; i++ {
			devices = append(devices, input(fmt.Sprintf("In %d", i), false))
		}
		return updateMsg{Devices: devices}
	}

	tests := []struct {
		name          string
		start         []tea.Msg
		msgs          []tea.Msg
		before, after int
	}{
		{name: "tab to the shorter list", start: []tea.Msg{resize(80, 24), list(2, 1)},
			msgs: []tea.Msg{tabKey}, before: 9, after: 9},
		{name: "tab to an empty list", start: []tea.Msg{resize(80, 24), list(3, 0)},
			msgs: []tea.Msg{tabKey}, before: 8, after: 8},
		{name: "tab to the taller list", start: []tea.Msg{resize(80, 24), list(1, 2)},
			msgs: []tea.Msg{tabKey}, before: 9, after: 9},
		{name: "selection", start: []tea.Msg{resize(80, 24), list(2, 1)},
			msgs: []tea.Msg{key('j'), key('k')}, before: 9, after: 9},
		{name: "scroll and tab", start: []tea.Msg{resize(60, 15), list(8, 1)},
			msgs: []tea.Msg{key('j'), key('j'), key('j'), key('j'), tabKey}, before: 3, after: 3},
		{name: "resize", start: []tea.Msg{resize(80, 24), list(2, 1)},
			msgs: []tea.Msg{resize(120, 40)}, before: 9, after: 17},
		{name: "taller list grows", start: []tea.Msg{resize(80, 24), list(2, 1)},
			msgs: []tea.Msg{list(3, 1)}, before: 9, after: 8},
		{name: "taller list shrinks", start: []tea.Msg{resize(80, 24), list(2, 1)},
			msgs: []tea.Msg{list(1, 1)}, before: 9, after: 11},
		{name: "shorter list grows", start: []tea.Msg{resize(80, 24), list(2, 1)},
			msgs: []tea.Msg{list(2, 2)}, before: 9, after: 9},
		{name: "updates paused", start: []tea.Msg{resize(80, 24), list(2, 1)},
			msgs: []tea.Msg{updateMsg{Err: errors.New("boom")}}, before: 9, after: 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := send(New(noUpdates, Actions{}), tt.start...)
			if got := tabsLine(t, m.View().Content); got != tt.before {
				t.Errorf("tabs start on line %d, want %d", got, tt.before)
			}
			// Each step must keep or reach the line, so no message moves it halfway.
			for i, msg := range tt.msgs {
				m = send(m, msg)
				if got := tabsLine(t, m.View().Content); got != tt.after {
					t.Errorf("step %d: tabs on line %d, want %d", i+1, got, tt.after)
				}
			}
		})
	}
}

func TestDeviceList(t *testing.T) {
	devices := []audio.Device{
		output("Headphones", true),
		output("Speakers", false),
		input("Mic A", true),
	}
	content := send(New(noUpdates, Actions{}), session(devices...)...).View().Content
	plain := ansi.Strip(content)

	if !strings.Contains(plain, "[Outputs 2]") || !strings.Contains(plain, "Inputs 1") {
		t.Errorf("content = %q, want tabs [Outputs 2] and Inputs 1", plain)
	}
	if strings.Contains(plain, "Mic A") {
		t.Errorf("Outputs lists an input: %q", plain)
	}
	if strings.Index(plain, "Headphones") > strings.Index(plain, "Speakers") {
		t.Errorf("Outputs are not in the received order: %q", plain)
	}

	inputs := send(New(noUpdates, Actions{}), append(session(devices...), tabKey)...).View().Content
	if !strings.Contains(ansi.Strip(inputs), "Mic A") || strings.Contains(ansi.Strip(inputs), "Speakers") {
		t.Errorf("Inputs content = %q, want only Mic A", ansi.Strip(inputs))
	}
}

func TestListScrolls(t *testing.T) {
	var devices []audio.Device
	for i := 1; i <= 8; i++ {
		devices = append(devices, output(fmt.Sprintf("Out %d", i), false))
	}
	m := send(New(noUpdates, Actions{}), resize(60, 15), updateMsg{Devices: devices})

	for step := 0; step < len(devices); step++ {
		if step > 0 {
			m = send(m, key('j'))
		}
		lines := screenLines(m.View().Content)
		name := selectedName(m.View().Content)
		if name != fmt.Sprintf("Out %d", step+1) {
			t.Fatalf("step %d: selected = %q, want %q", step, name, fmt.Sprintf("Out %d", step+1))
		}
		if got := strings.Count(strings.Join(lines, "\n"), "%"); got != 2 {
			t.Errorf("step %d: %d devices shown, want 2", step, got)
		}
		if !strings.Contains(lines[len(lines)-1], "j/k move") {
			t.Errorf("step %d: last row = %q, want the footer", step, lines[len(lines)-1])
		}
	}
}

func TestMoveShortcut(t *testing.T) {
	two := []audio.Device{output("Speakers", false), output("TV", false)}
	one := []audio.Device{output("Speakers", false)}
	tests := []struct {
		name string
		msgs []tea.Msg
		want bool
	}{
		{name: "two devices", msgs: session(two...), want: true},
		{name: "one device", msgs: session(one...)},
		{name: "no devices", msgs: session()},
		{name: "loading", msgs: []tea.Msg{resize(80, 24)}},
		{name: "failure", msgs: []tea.Msg{resize(80, 24), updateMsg{Err: errors.New("boom")}}},
		{name: "notice", msgs: append(session(two...), resize(59, 15))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := send(New(noUpdates, Actions{}), tt.msgs...).View().Content
			if got := strings.Contains(ansi.Strip(content), "j/k move"); got != tt.want {
				t.Errorf("j/k move shown = %v, want %v in %q", got, tt.want, ansi.Strip(content))
			}
		})
	}
}

func TestEmptyTab(t *testing.T) {
	tests := []struct {
		name     string
		devices  []audio.Device
		keys     []tea.Msg
		wantText string
		wantTab  string
	}{
		{name: "no outputs", devices: []audio.Device{input("Mic", true)},
			wantText: "No output devices", wantTab: "[Outputs 0]"},
		{name: "no inputs", devices: []audio.Device{output("Speakers", true)}, keys: []tea.Msg{tabKey},
			wantText: "No input devices", wantTab: "[Inputs 0]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := ansi.Strip(send(New(noUpdates, Actions{}), append(session(tt.devices...), tt.keys...)...).View().Content)
			if !strings.Contains(content, tt.wantText) || !strings.Contains(content, tt.wantTab) {
				t.Errorf("content = %q, want %q and %q", content, tt.wantText, tt.wantTab)
			}
		})
	}
}

// failureHints lists the guidance of every known cause.
var failureHints = []string{
	"Install the missing audio tool.",
	"Check that the audio service is running.",
	"The audio service did not respond in time.",
	"The audio service sent an unexpected response.",
}

func TestFailureKnownCauses(t *testing.T) {
	tests := []struct {
		name string
		err  error
		hint string
	}{
		{name: "tool not found", err: fmt.Errorf("list devices: %w", audio.ErrToolNotFound), hint: failureHints[0]},
		{name: "service unavailable", err: fmt.Errorf("list devices: %w", audio.ErrServiceUnavailable), hint: failureHints[1]},
		{name: "timeout", err: fmt.Errorf("list devices: %w", audio.ErrTimeout), hint: failureHints[2]},
		{name: "invalid response", err: fmt.Errorf("list devices: %w", audio.ErrInvalidResponse), hint: failureHints[3]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := ansi.Strip(send(New(noUpdates, Actions{}), resize(80, 24), updateMsg{Err: tt.err}).View().Content)
			for _, want := range []string{"Could not read audio devices", tt.hint, tt.err.Error()} {
				if !strings.Contains(content, want) {
					t.Errorf("content = %q, want it to contain %q", content, want)
				}
			}
			if regexp.MustCompile(`(Outputs|Inputs) \d`).MatchString(content) {
				t.Errorf("content = %q, want the tabs without a number", content)
			}
		})
	}
}

func TestFailureUnknownCause(t *testing.T) {
	content := ansi.Strip(send(New(noUpdates, Actions{}), resize(80, 24), updateMsg{Err: errors.New("boom")}).View().Content)
	if !strings.Contains(content, "Could not read audio devices") || !strings.Contains(content, "boom") {
		t.Errorf("content = %q, want the title and the cause", content)
	}
	for _, hint := range failureHints {
		if strings.Contains(content, hint) {
			t.Errorf("content = %q, want no guidance for an unknown cause", content)
		}
	}
}

func TestFailureLongCauseIsCut(t *testing.T) {
	long := strings.Repeat("x", 500) + "\n\x1b]0;evil\x07" + strings.Repeat("y", 500)
	const width = 80
	content := send(New(noUpdates, Actions{}), resize(width, 24), updateMsg{Err: errors.New(long)}).View().Content

	causeRows := 0
	for _, line := range screenLines(content) {
		if w := lipgloss.Width(line); w > width {
			t.Errorf("row width = %d, want <= %d", w, width)
		}
		if strings.ContainsAny(line, "xy") {
			causeRows++
		}
		if strings.Contains(line, "evil") {
			t.Errorf("row %q shows the escape sequence payload", line)
		}
	}
	if causeRows == 0 || causeRows > maxCauseLines {
		t.Errorf("cause takes %d rows, want 1 to %d", causeRows, maxCauseLines)
	}
}

func TestKeysWorkWhileLoadingAndAfterFailure(t *testing.T) {
	tests := []struct {
		name string
		msgs []tea.Msg
	}{
		{name: "loading", msgs: nil},
		{name: "failure", msgs: []tea.Msg{updateMsg{Err: errors.New("boom")}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := append([]tea.Msg{resize(80, 24), colorProfile(colorprofile.TrueColor), backgroundMsg(true)}, tt.msgs...)

			tabbed := send(New(noUpdates, Actions{}), append(base, tabKey)...).View().Content
			if !strings.Contains(ansi.Strip(tabbed), "[Inputs]") {
				t.Errorf("Tab did not switch to Inputs: %q", ansi.Strip(tabbed))
			}

			themed := send(New(noUpdates, Actions{}), append(base, key('t'))...).View()
			if got := hex(themed.BackgroundColor); got != "#FAF9FB" {
				t.Errorf("background after t = %q, want the light %q", got, "#FAF9FB")
			}

			_, cmd := send(New(noUpdates, Actions{}), base...).Update(key('q'))
			if cmd == nil {
				t.Fatal("q returned no command, want quit")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Errorf("q command = %#v, want tea.QuitMsg", cmd())
			}
		})
	}
}

func TestResponseDuringNoticeAppearsAfterResize(t *testing.T) {
	m := send(New(noUpdates, Actions{}), resize(80, 24), resize(59, 15), updateMsg{Devices: []audio.Device{output("Speakers", true)}})
	if strings.Contains(ansi.Strip(m.View().Content), "Speakers") {
		t.Errorf("notice shows the device list: %q", ansi.Strip(m.View().Content))
	}
	content := send(m, resize(60, 15)).View().Content
	if !strings.Contains(ansi.Strip(content), "Speakers") {
		t.Errorf("content after resize = %q, want the device list", ansi.Strip(content))
	}
}

// TestListHiddenLabelsAndRows checks the rows of the list at the start, the
// middle and the end of 8 devices in 60x15: the label for what is hidden, the
// empty row between two devices, and the label on the last content row.
// TestThreeDevicesFitMinimum checks that a short list shows all its devices
// at the minimum size, with no hidden-device label.
func TestThreeDevicesFitMinimum(t *testing.T) {
	devices := []audio.Device{output("Out 1", true), output("Out 2", false), output("Out 3", false)}
	m := send(New(noUpdates, Actions{}), resize(minWidth, minHeight), updateMsg{Devices: devices})
	screen := m.View().Content
	for _, name := range []string{"Out 1", "Out 2", "Out 3"} {
		if !strings.Contains(screen, name) {
			t.Errorf("screen does not show %q:\n%s", name, screen)
		}
	}
	if strings.Contains(screen, "more") {
		t.Errorf("screen shows a hidden-device label:\n%s", screen)
	}
}

func TestListHiddenLabelsAndRows(t *testing.T) {
	var devices []audio.Device
	for i := 1; i <= 8; i++ {
		devices = append(devices, output(fmt.Sprintf("Out %d", i), false))
	}
	labels := map[int]string{0: "↓ 6 more", 4: "↑ 3 more · ↓ 3 more", 7: "↑ 6 more"}
	m := send(New(noUpdates, Actions{}), resize(60, 15), updateMsg{Devices: devices})
	for step := 0; step < len(devices); step++ {
		if step > 0 {
			m = send(m, key('j'))
		}
		lines := screenLines(m.View().Content)
		if want, ok := labels[step]; ok && !strings.Contains(lines[11], want) {
			t.Errorf("step %d: last content row = %q, want label %q", step, lines[11], want)
		}
		if step == 0 && strings.TrimSpace(lines[6]) != "" {
			t.Errorf("row 6 = %q, want an empty row between devices", lines[6])
		}
	}
}

func TestFailureCauseIsCleaned(t *testing.T) {
	content := send(New(noUpdates, Actions{}), resize(80, 24), updateMsg{Err: errors.New("A\x1b]0;evil\x07B")}).View().Content
	if strings.Contains(content, "evil") {
		t.Errorf("content = %q, want the escape sequence removed from the cause", content)
	}
}

func TestFailureTitleIsError(t *testing.T) {
	st := colored()
	m := send(New(noUpdates, Actions{}), colorProfile(colorprofile.TrueColor), backgroundMsg(true), resize(80, 24), updateMsg{Err: errors.New("boom")})
	if !strings.Contains(m.View().Content, st.failure.Render("Could not read audio devices")) {
		t.Errorf("title is not in the failure color")
	}
}
