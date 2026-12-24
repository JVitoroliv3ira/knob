package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

func intPtr(n int) *int { return &n }

func TestCleanText(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{name: "plain text is unchanged", in: "Áudio interno", want: "Áudio interno"},
		{name: "SGR sequence is removed", in: "A\x1b[31mB\x1b[0mC", want: "ABC"},
		{name: "OSC sequence is removed", in: "A\x1b]0;evil\x07B", want: "AB"},
		{name: "control characters become spaces", in: "A\nB\tC", want: "A B C"},
		{name: "bidi override is removed", in: "A\u202eB", want: "AB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanText(tt.in); got != tt.want {
				t.Errorf("cleanText(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestDeviceState(t *testing.T) {
	tr, fa := true, false
	tests := []struct {
		name            string
		defaultDev, mut *bool
		want            string
	}{
		{name: "default and muted", defaultDev: &tr, mut: &tr, want: "default · muted"},
		{name: "default only", defaultDev: &tr, mut: &fa, want: "default"},
		{name: "default and mute unknown", defaultDev: &tr, mut: nil, want: "default · mute unknown"},
		{name: "muted only", defaultDev: &fa, mut: &tr, want: "muted"},
		{name: "neither", defaultDev: &fa, mut: &fa, want: ""},
		{name: "mute unknown only", defaultDev: &fa, mut: nil, want: "mute unknown"},
		{name: "default unknown and muted", defaultDev: nil, mut: &tr, want: "default unknown · muted"},
		{name: "default unknown only", defaultDev: nil, mut: &fa, want: "default unknown"},
		{name: "both unknown", defaultDev: nil, mut: nil, want: "default unknown · mute unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := audio.Device{Default: tt.defaultDev, Muted: tt.mut}
			if got := deviceState(d, i18n.English); got != tt.want {
				t.Errorf("deviceState() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFilledCells(t *testing.T) {
	tests := []struct{ volume, want int }{
		{volume: 0, want: 0},
		{volume: 1, want: 1},
		{volume: 40, want: 20},
		{volume: 99, want: 48},
		{volume: 100, want: 49},
		{volume: 108, want: 49},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("volume %d", tt.volume), func(t *testing.T) {
			if got := filledCells(tt.volume, 49); got != tt.want {
				t.Errorf("filledCells(%d, 49) = %d, want %d", tt.volume, got, tt.want)
			}
		})
	}
}

// renderDeviceNoColor renders d with the plain styles of a terminal without color.
func renderDeviceNoColor(d audio.Device, selected bool, width int) []string {
	return renderDevice(d, selected, width, i18n.English, newStyles(theme{}))
}

// deviceAt is a device with a volume of 40%, the default, and not muted.
func deviceAt(name string) audio.Device {
	tr, fa := true, false
	return audio.Device{Name: name, Volume: intPtr(40), Default: &tr, Muted: &fa}
}

var deviceWidths = []int{58, 72}

func TestRenderDeviceMarker(t *testing.T) {
	for _, width := range deviceWidths {
		tests := []struct {
			name     string
			selected bool
			prefix   string
		}{
			{name: "selected", selected: true, prefix: "❯ "},
			{name: "unselected", selected: false, prefix: "  "},
		}
		for _, tt := range tests {
			t.Run(fmt.Sprintf("%s at %d", tt.name, width), func(t *testing.T) {
				lines := renderDeviceNoColor(deviceAt("soundcore"), tt.selected, width)
				if !strings.HasPrefix(lines[0], tt.prefix) {
					t.Errorf("line 1 = %q, want prefix %q", lines[0], tt.prefix)
				}
			})
		}
	}
}

func TestRenderDeviceRightEdge(t *testing.T) {
	for _, width := range deviceWidths {
		tests := []struct {
			name   string
			volume int
			want   string
		}{
			{name: "40 percent", volume: 40, want: "40%"},
			{name: "108 percent shows the real value", volume: 108, want: "108%"},
		}
		for _, tt := range tests {
			t.Run(fmt.Sprintf("%s at %d", tt.name, width), func(t *testing.T) {
				d := deviceAt("soundcore")
				d.Volume = intPtr(tt.volume)
				lines := renderDeviceNoColor(d, false, width)
				if lipgloss.Width(lines[0]) != width || !strings.HasSuffix(lines[0], "default") {
					t.Errorf("line 1 = %q, want width %d ending in %q", lines[0], width, "default")
				}
				if lipgloss.Width(lines[1]) != width || !strings.HasSuffix(lines[1], tt.want) {
					t.Errorf("line 2 = %q, want width %d ending in %q", lines[1], width, tt.want)
				}
			})
		}
	}
}

func TestRenderDeviceLongName(t *testing.T) {
	names := map[string]string{
		"100 letters": strings.Repeat("A", 100),
		"60 wide":     strings.Repeat("音", 60),
	}
	state := regexp.MustCompile(`…\s{2,}default$`)
	for _, width := range deviceWidths {
		for name, text := range names {
			t.Run(fmt.Sprintf("%s at %d", name, width), func(t *testing.T) {
				lines := renderDeviceNoColor(deviceAt(text), false, width)
				if lipgloss.Width(lines[0]) > width {
					t.Errorf("line 1 width = %d, want <= %d", lipgloss.Width(lines[0]), width)
				}
				if !state.MatchString(lines[0]) {
					t.Errorf("line 1 = %q, want the name cut with … and two or more spaces before the state", lines[0])
				}
			})
		}
	}
}

func TestRenderDeviceUnknownVolume(t *testing.T) {
	for _, width := range deviceWidths {
		t.Run(fmt.Sprintf("at %d", width), func(t *testing.T) {
			d := deviceAt("soundcore")
			d.Volume = nil
			line := renderDeviceNoColor(d, false, width)[1]
			if !strings.Contains(line, "unknown") {
				t.Errorf("line 2 = %q, want %q", line, "unknown")
			}
			for _, sym := range []string{"█", "░", "%"} {
				if strings.Contains(line, sym) {
					t.Errorf("line 2 = %q, want no %q", line, sym)
				}
			}
		})
	}
}

func TestRenderBarColors(t *testing.T) {
	const width = 49
	for _, v := range []struct {
		name string
		t    theme
	}{
		{name: "dark", t: theme{colors: true, variant: dark}},
		{name: "light", t: theme{colors: true, variant: light}},
	} {
		t.Run(v.name, func(t *testing.T) {
			st := newStyles(v.t)
			// Cells of one style are one escape run, so the expected text is
			// rendered the same way: a run of width cells, not one cell.
			level := st.level.Render("█")
			failure := st.failure.Render("█")
			fullLevel := st.level.Render(strings.Repeat("█", width))
			fullSecondary := st.secondary.Render(strings.Repeat("█", width))

			t.Run("100 percent is only level", func(t *testing.T) {
				if bar := renderBar(100, false, width, st); bar != fullLevel {
					t.Errorf("bar = %q, want only level %q", bar, fullLevel)
				}
			})
			t.Run("101 percent goes from level to failure", func(t *testing.T) {
				bar := renderBar(101, false, width, st)
				if !strings.HasPrefix(bar, level) || !strings.HasSuffix(bar, failure) {
					t.Errorf("bar = %q, want level first and failure last", bar)
				}
			})
			t.Run("108 percent muted is only secondary", func(t *testing.T) {
				if bar := renderBar(108, true, width, st); bar != fullSecondary {
					t.Errorf("bar = %q, want only secondary %q", bar, fullSecondary)
				}
			})
			t.Run("108 percent without color has no color sequence", func(t *testing.T) {
				checkNoColorSequences(t, renderBar(108, false, width, newStyles(theme{})))
			})
		})
	}
}

// colored returns the styles of the dark theme with colors on.
func colored() styles { return newStyles(theme{colors: true, variant: dark}) }

func TestRenderDeviceCleansName(t *testing.T) {
	d := deviceAt("A\x1b[31mB\x1b[0m\tC")
	line := renderDeviceNoColor(d, false, 58)[0]
	if strings.Contains(line, "\x1b") || strings.Contains(line, "\t") {
		t.Errorf("line 1 = %q, want the name cleaned of escapes and tabs", line)
	}
	if !strings.HasPrefix(line, "  AB C") {
		t.Errorf("line 1 = %q, want it to start with %q", line, "  AB C")
	}
}

func TestRenderDeviceNameAndStateStyles(t *testing.T) {
	st := colored()
	d := deviceAt("soundcore")
	selected := renderDevice(d, true, 58, i18n.English, st)[0]
	if !strings.Contains(selected, st.accent.Render("soundcore")) {
		t.Errorf("selected name is not in accent: %q", selected)
	}
	plain := renderDevice(d, false, 58, i18n.English, st)[0]
	if !strings.Contains(plain, st.text.Render("soundcore")) {
		t.Errorf("unselected name is not in text: %q", plain)
	}
	if !strings.Contains(plain, st.secondary.Render("default")) {
		t.Errorf("state is not in secondary: %q", plain)
	}
}

func TestRenderVolumeMutedAboveHundredIsNotGradient(t *testing.T) {
	st := colored()
	d := deviceAt("soundcore")
	d.Volume = intPtr(108)
	d.Muted = boolPtr(true)
	line := renderDevice(d, false, 58, i18n.English, st)[1]
	if strings.Contains(line, st.failure.Render("█")) {
		t.Errorf("muted device at 108%% shows the failure color: %q", line)
	}
	if !strings.Contains(line, st.secondary.Render(strings.Repeat("█", 49))) {
		t.Errorf("muted device at 108%% is not drawn in secondary: %q", line)
	}
}
