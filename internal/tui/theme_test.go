package tui

import (
	"fmt"
	"math"
	"testing"
)

type step func(theme) theme

func detect(isDark bool) step {
	return func(t theme) theme { return t.detected(isDark) }
}

func toggle(t theme) theme { return t.toggled() }

func TestThemeVariant(t *testing.T) {
	colored := theme{colors: true}

	tests := []struct {
		name       string
		start      theme
		steps      []step
		wantVar    variant
		wantChosen bool
	}{
		{name: "no reply uses dark", start: colored, wantVar: dark},
		{name: "light background", start: colored, steps: []step{detect(false)}, wantVar: light},
		{name: "dark background", start: colored, steps: []step{detect(true)}, wantVar: dark},
		{name: "toggle switches to light", start: colored, steps: []step{toggle}, wantVar: light, wantChosen: true},
		{name: "toggle twice returns to dark", start: colored, steps: []step{toggle, toggle}, wantVar: dark, wantChosen: true},
		{name: "toggle after detection wins", start: colored, steps: []step{detect(false), toggle}, wantVar: dark, wantChosen: true},
		{name: "late reply does not override toggle", start: colored, steps: []step{toggle, detect(true)}, wantVar: light, wantChosen: true},
		{name: "no colors ignores toggle", start: theme{}, steps: []step{toggle}, wantVar: dark, wantChosen: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.start
			for _, s := range tt.steps {
				got = s(got)
			}
			if got.variant != tt.wantVar {
				t.Errorf("variant = %v, want %v", got.variant, tt.wantVar)
			}
			if got.chosen != tt.wantChosen {
				t.Errorf("chosen = %v, want %v", got.chosen, tt.wantChosen)
			}
		})
	}
}

// relativeLuminance and contrast follow the WCAG 2 definitions.
func relativeLuminance(t *testing.T, hex string) float64 {
	t.Helper()
	var r, g, b uint8
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
		t.Fatalf("parse color %q: %v", hex, err)
	}
	linear := func(c uint8) float64 {
		v := float64(c) / 255
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

func contrast(t *testing.T, a, b string) float64 {
	t.Helper()
	la, lb := relativeLuminance(t, a), relativeLuminance(t, b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func TestPaletteContrast(t *testing.T) {
	const minContrast = 4.5

	tests := []struct {
		name    string
		variant variant
	}{
		{name: "dark", variant: dark},
		{name: "light", variant: light},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := tt.variant.palette()
			for role, fg := range map[string]string{
				"text":      p.text,
				"accent":    p.accent,
				"secondary": p.secondary,
				"level":     p.level,
				"failure":   p.failure,
			} {
				if got := contrast(t, fg, p.background); got < minContrast {
					t.Errorf("%s contrast = %.2f, want at least %.1f", role, got, minContrast)
				}
			}
			for i, c := range newStyles(theme{colors: true, variant: tt.variant}).gradient(63) {
				if got := contrast(t, hex(c.GetForeground()), p.background); got < minContrast {
					t.Errorf("gradient step %d contrast = %.2f, want at least %.1f", i, got, minContrast)
				}
			}
		})
	}
}
