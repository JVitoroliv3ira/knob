package tui

import (
	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestResponsiveLayout(t *testing.T) {
	name := "界👩‍💻 very long device name"
	devices := []audio.Device{{ID: "id", Name: name, Direction: audio.Output}}
	for _, size := range [][2]int{{80, 24}, {20, 10}, {13, 12}, {9, 24}, {1, 1}} {
		t.Run("layout", func(t *testing.T) {
			got := renderSized("PipeWire", devices, nil, 0, [2]int{0, -1}, false, nil, size[0], size[1], 0)
			for _, line := range strings.Split(got, "\n") {
				if ansi.StringWidth(line) > size[0] {
					t.Errorf("width %d > %d: %q", ansi.StringWidth(line), size[0], line)
				}
			}
			if !strings.Contains(got, "50% (example)") {
				t.Errorf("volume omitted: %q", got)
			}
		})
	}
}
func TestResponsiveSanitizesAndScrolls(t *testing.T) {
	ds := make([]audio.Device, 12)
	for i := range ds {
		ds[i] = audio.Device{ID: string(rune('a' + i)), Name: "device", Direction: audio.Output}
	}
	ds[11].Name = "bad\tname\n\x1b[31m"
	got := renderSized("PipeWire", ds, nil, 0, [2]int{11, -1}, false, nil, 20, 6, 0)
	if strings.Contains(got, "\x1b[") {
		t.Fatal("escape emitted")
	}
	if !strings.Contains(got, "❯") {
		t.Fatal("selection missing")
	}
	if strings.Count(got, "\n") > 5 {
		t.Fatal("height overflow")
	}
}
