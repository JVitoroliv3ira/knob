package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func testView(backend string, outputs, inputs []audio.Device, tab int, selected [2]int, width, height int) string {
	return renderView(model{snapshot: audio.Snapshot{BackendLabel: backend}, outputs: outputs, inputs: inputs, tab: tab, selected: selected, width: width, height: height})
}

func TestCompactDeviceList(t *testing.T) {
	outputs, inputs := make([]audio.Device, 100), make([]audio.Device, 100)
	for i := range outputs {
		outputs[i] = audio.Device{ID: "o", Name: "Output device", Direction: audio.Output}
		inputs[i] = audio.Device{ID: "i", Name: "Input device", Direction: audio.Input}
	}
	for tab, device := range []string{"Output device", "Input device"} {
		got := ansi.Strip(testView("PipeWire", outputs, inputs, tab, [2]int{46, 57}, 32, 10))
		lines := strings.Split(got, "\n")
		if len(lines) != 10 {
			t.Fatalf("got %d rows: %q", len(lines), got)
		}
		for _, want := range []string{"Knob", "Outputs (100)", "Inputs (100)", "❯ " + device, "Unmuted (example)", "50% (example)"} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in %q", want, got)
			}
		}
		if !strings.Contains(lines[9], "j/k Move · Tab · q Quit") {
			t.Errorf("footer not on row 10: %q", lines[9])
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > 32 {
				t.Errorf("line exceeds 24 cells: %q", line)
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
	devices := []audio.Device{{ID: "1", Name: "One", Direction: audio.Output}, {ID: "2", Name: "A longer device", Direction: audio.Output}}
	for _, size := range [][2]int{{48, 10}, {120, 24}} {
		got := ansi.Strip(testView("PipeWire", devices, nil, 0, [2]int{0, -1}, size[0], size[1]))
		lines := strings.Split(got, "\n")
		if len(lines) != size[1] {
			t.Fatalf("size %v got %d rows", size, len(lines))
		}
		var statusCols, percentCols []int
		var deviceRows []int
		for row, line := range lines {
			if i := strings.Index(line, "Unmuted (example)"); i >= 0 {
				deviceRows = append(deviceRows, row)
				statusCols = append(statusCols, ansi.StringWidth(line[:i]))
			}
			if i := strings.Index(line, "50% (example)"); i >= 0 {
				percentCols = append(percentCols, ansi.StringWidth(line[:i]))
				if !strings.Contains(line, "██████████░░░░░░░░░░") {
					t.Errorf("bar missing: %q", line)
				}
			}
		}
		wantVisible := 2
		if len(statusCols) != wantVisible || (len(statusCols) > 1 && statusCols[0] != statusCols[1]) {
			t.Errorf("unaligned status columns %v: %q", statusCols, got)
		}
		if len(percentCols) != wantVisible || (len(percentCols) > 1 && percentCols[0] != percentCols[1]) {
			t.Errorf("unaligned percentage columns %v: %q", percentCols, got)
		}
		if len(deviceRows) != 2 || strings.TrimSpace(lines[deviceRows[1]-1]) != "" {
			t.Errorf("standard devices should have a blank separator: %q", got)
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
