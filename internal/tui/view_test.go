package tui

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func testView(backend string, outputs, inputs []audio.Device, tab int, selected [2]int, width, height int) string {
	return renderView(model{snapshot: audio.Snapshot{BackendLabel: backend}, outputs: outputs, inputs: inputs, tab: tab, selected: selected, width: width, height: height})
}

func TestDeviceStateLabels(t *testing.T) {
	cases := []struct {
		name                         string
		direction                    audio.Direction
		level                        *float64
		muted                        *bool
		wantLevel, wantMute, wantBar string
	}{
		{"amplified output", audio.Output, floatPtr(110), boolPtr(true), "Volume: 110%", "Muted", strings.Repeat("█", 20)},
		{"fractional input", audio.Input, floatPtr(40.5), boolPtr(false), "Gain: 40.5%", "Unmuted", strings.Repeat("█", 8) + strings.Repeat("░", 12)},
		{"zero input", audio.Input, floatPtr(0), boolPtr(false), "Gain: 0%", "Unmuted", strings.Repeat("░", 20)},
		{"negative zero", audio.Input, floatPtr(math.Copysign(0, -1)), boolPtr(false), "Gain: 0%", "Unmuted", strings.Repeat("░", 20)},
		{"unknown output", audio.Output, nil, boolPtr(true), "Volume: unknown", "Muted", ""},
		{"unknown input", audio.Input, nil, nil, "Gain: unknown", "Mute unknown", ""},
		{"known level unknown mute", audio.Output, floatPtr(25), nil, "Volume: 25%", "Mute unknown", strings.Repeat("█", 5) + strings.Repeat("░", 15)},
		{"negative level", audio.Output, floatPtr(-1), boolPtr(false), "Volume: unknown", "Unmuted", ""},
		{"nan level", audio.Output, floatPtr(math.NaN()), boolPtr(false), "Volume: unknown", "Unmuted", ""},
		{"positive infinity", audio.Output, floatPtr(math.Inf(1)), boolPtr(false), "Volume: unknown", "Unmuted", ""},
		{"negative infinity", audio.Output, floatPtr(math.Inf(-1)), boolPtr(false), "Volume: unknown", "Unmuted", ""},
		{"largest finite level", audio.Output, floatPtr(math.MaxFloat64), boolPtr(false), "Volume: 1.79769e+308%", "Unmuted", strings.Repeat("█", 20)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			device := audio.Device{ID: "id", Name: "Device", Direction: tc.direction, LevelPercent: tc.level, Muted: tc.muted}
			for _, size := range [][2]int{{48, 10}, {32, 10}} {
				plain := ansi.Strip(testView("PipeWire", []audio.Device{device}, []audio.Device{device}, 0, [2]int{0, -1}, size[0], size[1]))
				lines := strings.Split(plain, "\n")
				if len(lines) != size[1] {
					t.Fatalf("got %d rows", len(lines))
				}
				if !hasTrimmedField(plain, tc.wantLevel) || !hasTrimmedField(plain, tc.wantMute) || strings.Contains(plain, "(example)") {
					t.Errorf("missing complete labels %q / %q: %q", tc.wantLevel, tc.wantMute, plain)
				}
				if size[0] == 32 && strings.ContainsAny(plain, "█░") {
					t.Errorf("compact view has bar: %q", plain)
				}
				if size[0] == 48 {
					if tc.wantBar == "" && strings.ContainsAny(plain, "█░") {
						t.Errorf("unknown level has bar: %q", plain)
					}
					if tc.wantBar != "" && !strings.Contains(plain, tc.wantBar) {
						t.Errorf("bar %q missing: %q", tc.wantBar, plain)
					}
				}
				for _, line := range lines {
					if ansi.StringWidth(line) > size[0] {
						t.Errorf("line too wide: %q", line)
					}
				}
			}
		})
	}
}

func floatPtr(v float64) *float64 { return &v }
func boolPtr(v bool) *bool        { return &v }
func hasTrimmedField(text, want string) bool {
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(" "+strings.TrimSpace(line)+" ", " "+want+" ") {
			return true
		}
	}
	return false
}

func TestCompactDeviceList(t *testing.T) {
	for _, count := range []int{100, 10000} {
		outputs, inputs := make([]audio.Device, count), make([]audio.Device, count)
		for i := range outputs {
			outputs[i] = audio.Device{ID: "o", Name: "Output device", Direction: audio.Output}
			inputs[i] = audio.Device{ID: "i", Name: "Input device", Direction: audio.Input}
		}
		outputs[46].LevelPercent, outputs[46].Muted = floatPtr(25), boolPtr(false)
		inputs[57].LevelPercent, inputs[57].Muted = floatPtr(40.5), boolPtr(true)
		for tab, device := range []struct{ name, level, mute string }{{"Output device", "Volume: 25%", "Unmuted"}, {"Input device", "Gain: 40.5%", "Muted"}} {
			got := ansi.Strip(testView("PipeWire", outputs, inputs, tab, [2]int{46, 57}, 32, 10))
			lines := strings.Split(got, "\n")
			if len(lines) != 10 {
				t.Fatalf("got %d rows: %q", len(lines), got)
			}
			for _, want := range []string{"Knob", "Outputs (" + strconv.Itoa(count) + ")", "Inputs (" + strconv.Itoa(count) + ")", "❯ " + device.name, device.level, device.mute, "PipeWire"} {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in %q", want, got)
				}
			}
			if strings.ContainsAny(got, "█░") || !strings.Contains(lines[9], "j/k Move · Tab · q Quit") {
				t.Errorf("bar/footer invalid: %q", got)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > 32 {
					t.Errorf("line too wide: %q", line)
				}
			}
		}
	}
	for tab, want := range []string{"No output devices", "No input devices"} {
		got := ansi.Strip(testView("PipeWire", nil, nil, tab, [2]int{-1, -1}, 32, 10))
		if !strings.Contains(got, "(0)") || !strings.Contains(got, want) {
			t.Errorf("empty tab %d: %q", tab, got)
		}
	}
}

func TestStandardDeviceColumns(t *testing.T) {
	devices := []audio.Device{
		{ID: "1", Name: "One", Direction: audio.Output, LevelPercent: floatPtr(50), Muted: boolPtr(false)},
		{ID: "2", Name: "A longer device", Direction: audio.Output, Muted: boolPtr(true)},
	}
	for _, size := range [][2]int{{48, 10}, {120, 24}} {
		got := ansi.Strip(testView("PipeWire", devices, nil, 0, [2]int{0, -1}, size[0], size[1]))
		lines := strings.Split(got, "\n")
		if len(lines) != size[1] {
			t.Fatalf("size %v got %d rows", size, len(lines))
		}
		var muteCols, levelCols, itemRows []int
		for row, line := range lines {
			for _, label := range []string{"Unmuted", "Muted"} {
				if i := strings.Index(line, label); i >= 0 {
					muteCols = append(muteCols, ansi.StringWidth(line[:i]))
					itemRows = append(itemRows, row)
				}
			}
			for _, label := range []string{"Volume: 50%", "Volume: unknown"} {
				if i := strings.Index(line, label); i >= 0 {
					levelCols = append(levelCols, ansi.StringWidth(line[:i]))
					if label == "Volume: unknown" && strings.ContainsAny(line, "█░") {
						t.Errorf("unknown level has a bar: %q", line)
					}
				}
			}
		}
		if len(muteCols) != 2 || muteCols[0] != muteCols[1] || len(levelCols) != 2 || levelCols[0] != levelCols[1] || muteCols[0] != levelCols[0] {
			t.Errorf("unaligned columns mute=%v level=%v: %q", muteCols, levelCols, got)
		}
		if len(itemRows) != 2 || strings.TrimSpace(lines[itemRows[1]-1]) != "" {
			t.Errorf("missing item gap: %q", got)
		}
		if !strings.Contains(got, "██████████░░░░░░░░░░") || strings.Contains(got, "████████████████████") {
			t.Errorf("incorrect bar: %q", got)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > size[0] {
				t.Errorf("line too wide: %q", line)
			}
		}
		if size[0] == 120 {
			left := 0
			for _, line := range lines {
				if strings.Contains(line, "[Outputs") {
					left = strings.Index(line, "[Outputs")
				}
			}
			if left != 24 || layoutFor(size[0], size[1]).panelWidth != 72 {
				t.Errorf("panel margins/width incorrect: left=%d panel=%d", left, layoutFor(size[0], size[1]).panelWidth)
			}
		}
	}
}

func TestDefaultDeviceMarker(t *testing.T) {
	outputs := []audio.Device{
		{ID: "o1", Name: "Same", Direction: audio.Output, LevelPercent: floatPtr(25), Muted: boolPtr(false)},
		{ID: "o2", Name: "Same", Direction: audio.Output, LevelPercent: floatPtr(110), Muted: boolPtr(true)},
	}
	inputs := []audio.Device{
		{ID: "o2", Name: "Same", Direction: audio.Input, LevelPercent: floatPtr(0), Muted: boolPtr(false)},
		{ID: "i2", Name: "Same", Direction: audio.Input, LevelPercent: floatPtr(40.5), Muted: boolPtr(false)},
	}
	for _, tc := range []struct {
		tab       int
		devices   []audio.Device
		opposite  []audio.Device
		defaultID string
		marker    string
		level     string
	}{{0, outputs, inputs, "o2", "[Default] Same", "Volume: 110%"}, {1, inputs, outputs, "i2", "[Default] Same", "Gain: 40.5%"}} {
		for _, defaultID := range []string{tc.defaultID, "", "unmatched"} {
			m := model{outputs: outputs, inputs: inputs, snapshot: audio.Snapshot{DefaultOutputID: "o2", DefaultInputID: "i2"}, tab: tc.tab, selected: [2]int{0, 0}, width: 80, height: 24}
			if tc.tab == 0 {
				m.snapshot.DefaultOutputID = defaultID
			} else {
				m.snapshot.DefaultInputID = defaultID
			}
			plain := ansi.Strip(renderView(m))
			if defaultID == tc.defaultID {
				if !strings.Contains(plain, "❯ Same") || !strings.Contains(plain, tc.marker) || !strings.Contains(plain, tc.level) || strings.Count(plain, "[Default]") != 1 {
					t.Errorf("tab %d default %q: %q", tc.tab, defaultID, plain)
				}
			} else if strings.Contains(plain, "[Default]") {
				t.Errorf("unexpected marker for %q: %q", defaultID, plain)
			}
			other := m
			other.tab = 1 - tc.tab
			if !strings.Contains(ansi.Strip(renderView(other)), "[Default] Same") {
				t.Errorf("other direction default disappeared for %q", defaultID)
			}
		}
	}
	for _, tc := range []struct {
		tab         int
		emptyDevice audio.Device
		defaultID   string
	}{{0, audio.Device{ID: "", Name: "Empty", Direction: audio.Output}, ""}, {1, audio.Device{ID: "", Name: "Empty", Direction: audio.Input}, ""}} {
		outputs, inputs := []audio.Device{tc.emptyDevice}, []audio.Device{tc.emptyDevice}
		m := model{outputs: outputs, inputs: inputs, snapshot: audio.Snapshot{}, tab: tc.tab, selected: [2]int{0, 0}, width: 80, height: 24}
		if strings.Contains(ansi.Strip(renderView(m)), "[Default]") {
			t.Errorf("empty ID marked: %q", renderView(m))
		}
	}
}

func TestDefaultDeviceMarkerMinimumViewport(t *testing.T) {
	outputs, inputs := make([]audio.Device, 10000), make([]audio.Device, 10000)
	for i := range outputs {
		outputs[i] = audio.Device{ID: "o", Name: "Output", Direction: audio.Output, LevelPercent: floatPtr(25), Muted: boolPtr(false)}
		inputs[i] = audio.Device{ID: "i", Name: "Input", Direction: audio.Input, LevelPercent: floatPtr(40.5), Muted: boolPtr(true)}
	}
	outputs[5000] = audio.Device{ID: "default-out", Name: "界" + strings.Repeat("long-name-", 8), Direction: audio.Output, LevelPercent: floatPtr(25), Muted: boolPtr(false)}
	inputs[5000] = audio.Device{ID: "default-in", Name: "👩‍💻" + strings.Repeat("long-name-", 8), Direction: audio.Input, LevelPercent: floatPtr(40.5), Muted: boolPtr(false)}
	for tab, tc := range []struct{ level, mute, prefix string }{{"Volume: 25%", "Unmuted", "❯ [Default] 界"}, {"Gain: 40.5%", "Unmuted", "❯ [Default] 👩‍💻"}} {
		m := model{outputs: outputs, inputs: inputs, snapshot: audio.Snapshot{BackendLabel: "PipeWire", DefaultOutputID: "default-out", DefaultInputID: "default-in"}, tab: tab, selected: [2]int{5000, 5000}, width: 32, height: 10}
		got := renderView(m)
		plain := ansi.Strip(got)
		lines := strings.Split(got, "\n")
		for _, want := range []string{"Outputs (10000)", "Inputs (10000)", tc.prefix, tc.mute, tc.level, "PipeWire", "j/k Move · Tab · q Quit"} {
			if !strings.Contains(plain, want) {
				t.Errorf("missing %q: %q", want, plain)
			}
		}
		if len(lines) != 10 {
			t.Errorf("got %d rows", len(lines))
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > 32 {
				t.Errorf("overflow: %q", line)
			}
		}
	}
}

func TestResponsiveSanitizesAndScrolls(t *testing.T) {
	devices := make([]audio.Device, 12)
	for i := range devices {
		devices[i] = audio.Device{ID: "d", Name: "Device", Direction: audio.Output}
	}
	devices[11].Name = "界👩‍💻\t" + strings.Repeat("long-name-", 8) + "\nname\x1b]52;c;INJECTED\x07"
	m := model{snapshot: audio.Snapshot{BackendLabel: "PipeWire\x1b[31mBAD"}, outputs: devices, tab: 0, selected: [2]int{0, -1}, width: 80, height: 24}
	for i := 0; i < len(devices)-1; i++ {
		updated, _ := m.Update(keyRune('j'))
		m = updated.(model)
	}
	for _, size := range [][2]int{{80, 24}, {32, 10}} {
		m.width, m.height = size[0], size[1]
		got := renderView(m)
		plain := ansi.Strip(got)
		if !strings.Contains(plain, "❯") || !strings.Contains(plain, "界👩‍💻") {
			t.Errorf("selected endpoint not visible at %v: %q", size, plain)
		}
		if strings.Contains(got, "\x1b[") || strings.Contains(got, "\x1b]") || strings.Contains(plain, "INJECTED") {
			t.Errorf("terminal controls/payload leaked: %q", got)
		}
		if len(strings.Split(got, "\n")) != size[1] {
			t.Errorf("unexpected row count: %q", got)
		}
		for _, line := range strings.Split(got, "\n") {
			if ansi.StringWidth(line) > size[0] {
				t.Errorf("width overflow at %v: %q", size, line)
			}
		}
	}
	for i := len(devices) - 1; i > 0; i-- {
		updated, _ := m.Update(keyRune('k'))
		m = updated.(model)
	}
	for _, size := range [][2]int{{32, 10}, {80, 24}} {
		m.width, m.height = size[0], size[1]
		plain := ansi.Strip(renderView(m))
		if !strings.Contains(plain, "❯ Device") {
			t.Errorf("first endpoint not visible at %v: %q", size, plain)
		}
	}
}

func keyRune(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }

func TestFrameRegions(t *testing.T) {
	devices := []audio.Device{{ID: "1", Name: "Speaker", Direction: audio.Output}}
	for _, size := range [][2]int{{80, 24}, {120, 12}} {
		for _, state := range []struct{ name, body, footer string }{
			{"loading", "Loading audio devices…", "q / Ctrl+C Quit"},
			{"error", "Discovery failed: unavailable", "q / Ctrl+C Quit"},
			{"empty", "No output devices", "j/k Navigate   Tab Switch   q / Ctrl+C Quit"},
			{"device", "Speaker", "j/k Navigate   Tab Switch   q / Ctrl+C Quit"},
		} {
			t.Run(state.name, func(t *testing.T) {
				loading := state.name == "loading"
				var failure error
				outputs := devices
				if state.name == "error" {
					failure = errors.New("unavailable")
				}
				if state.name == "empty" {
					outputs = nil
				}
				m := model{snapshot: audio.Snapshot{BackendLabel: "PipeWire"}, outputs: outputs, loading: loading, failure: failure, selected: [2]int{0, -1}, width: size[0], height: size[1]}
				got := renderView(m)
				lines := strings.Split(got, "\n")
				if len(lines) != size[1] {
					t.Fatalf("got %d rows, want %d: %q", len(lines), size[1], got)
				}
				for _, line := range lines {
					if ansi.StringWidth(line) > size[0] {
						t.Errorf("line width %d > %d: %q", ansi.StringWidth(line), size[0], line)
					}
				}
				plain := ansi.Strip(got)
				if !strings.Contains(plain, "Knob") || !strings.Contains(plain, "PipeWire") || !strings.Contains(plain, state.body) {
					t.Errorf("missing frame content: %q", plain)
				}
				if !strings.Contains(strings.TrimSpace(lines[len(lines)-1]), state.footer) {
					t.Errorf("footer not on last row: %q", lines[len(lines)-1])
				}
			})
		}
	}
}

func TestTooSmallView(t *testing.T) {
	devices := []audio.Device{{ID: "1", Name: "Speaker", Direction: audio.Output}}
	for _, size := range [][2]int{{31, 10}, {32, 9}} {
		got := renderView(model{outputs: devices, selected: [2]int{0, -1}, width: size[0], height: size[1]})
		if !strings.Contains(got, "Terminal too small") || strings.Contains(got, "Speaker") || strings.Contains(got, "Outputs") {
			t.Errorf("size %v should show warning only: %q", size, got)
		}
		if size[0] == 31 && !strings.Contains(got, "32×10") {
			t.Errorf("minimum omitted from warning: %q", got)
		}
	}
	if got := renderView(model{width: 1, height: 1}); got != "!" {
		t.Errorf("1x1 = %q, want !", got)
	}
}

func TestWordmarkAtViewportLeft(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 12}} {
		lines := strings.Split(ansi.Strip(testView("PipeWire", nil, nil, 0, [2]int{-1, -1}, size[0], size[1])), "\n")
		if got := strings.Index(lines[0], "Knob"); got != 1 {
			t.Errorf("Knob begins at cell %d, want cell 1 after its existing left spacing", got)
		}
	}
}

func TestFooterBackendBadge(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {32, 10}} {
		got := testView("PipeWire", []audio.Device{{ID: "id", Name: "Speaker", Direction: audio.Output}}, nil, 0, [2]int{0, -1}, size[0], size[1])
		plain := ansi.Strip(got)
		lines := strings.Split(plain, "\n")
		if len(lines) != size[1] {
			t.Fatalf("size %v: got %d rows", size, len(lines))
		}
		if strings.Contains(lines[0], "PipeWire") || strings.Contains(lines[1], "PipeWire") {
			t.Errorf("backend remains in header: %q", plain)
		}
		shortcuts := "j/k Navigate   Tab Switch   q / Ctrl+C Quit"
		badgeRow := len(lines) - 1
		if size[0] == 32 {
			shortcuts = "j/k Move · Tab · q Quit"
			badgeRow--
		}
		if strings.Index(lines[badgeRow], "PipeWire") != 1 {
			t.Errorf("backend badge is not at the full-left footer edge: %q", lines[badgeRow])
		}
		shortcutStart := (size[0] - ansi.StringWidth(shortcuts)) / 2
		if strings.Index(lines[len(lines)-1], shortcuts) != shortcutStart {
			t.Errorf("shortcuts start at %d, want centered at %d: %q", strings.Index(lines[len(lines)-1], shortcuts), shortcutStart, lines[len(lines)-1])
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > size[0] {
				t.Errorf("line exceeds %d cells: %q", size[0], line)
			}
		}
	}
}
