package tui

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func spaces(n int) string { return strings.Repeat(" ", n) }

func TestSizeKnown(t *testing.T) {
	tests := []struct {
		name string
		s    size
		want bool
	}{
		{name: "zero size is unknown", s: size{}, want: false},
		{name: "1x1 is known", s: size{width: 1, height: 1}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.known(); got != tt.want {
				t.Errorf("known() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSizeFits(t *testing.T) {
	tests := []struct {
		name string
		s    size
		want bool
	}{
		{name: "60x15 fits", s: size{60, 15}, want: true},
		{name: "120x40 fits", s: size{120, 40}, want: true},
		{name: "59x15 does not fit", s: size{59, 15}, want: false},
		{name: "60x14 does not fit", s: size{60, 14}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.fits(); got != tt.want {
				t.Errorf("fits() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCentralBlock(t *testing.T) {
	tests := []struct {
		width, left, blockWidth int
	}{
		{width: 60, left: 1, blockWidth: 58},
		{width: 73, left: 1, blockWidth: 71},
		{width: 74, left: 1, blockWidth: 72},
		{width: 80, left: 4, blockWidth: 72},
		{width: 120, left: 24, blockWidth: 72},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("width %d", tt.width), func(t *testing.T) {
			got := centralBlock(tt.width)
			if got.left != tt.left || got.width != tt.blockWidth {
				t.Errorf("centralBlock(%d) = %+v, want left %d width %d", tt.width, got, tt.left, tt.blockWidth)
			}
		})
	}
}

func TestComposeScreen(t *testing.T) {
	base := regions{
		name:    "Knob",
		tabs:    "[Outputs]   Inputs",
		content: "Outputs will be listed here",
		actions: "h/l volume",
		footer:  "tab switch · t theme · q quit",
	}

	// 100 lines of 200 columns: only 8 rows fit at 60x15, each cut to 58 columns.
	long := base
	long.content = strings.TrimSuffix(strings.Repeat(strings.Repeat("x", 200)+"\n", 100), "\n")
	cut := make([]string, 8)
	for i := range cut {
		cut[i] = strings.Repeat("x", 58)
	}

	tests := []struct {
		name          string
		width, height int
		left          int
		tabsLine      int
		r             regions
		wantContent   []string
		wantActions   string
	}{
		{name: "60x15", width: 60, height: 15, left: 1, tabsLine: 7, r: base,
			wantContent: []string{"Outputs will be listed here"}, wantActions: "h/l volume"},
		{name: "80x24", width: 80, height: 24, left: 4, tabsLine: 11, r: base,
			wantContent: []string{"Outputs will be listed here"}, wantActions: "h/l volume"},
		{name: "120x40", width: 120, height: 40, left: 24, tabsLine: 19, r: base,
			wantContent: []string{"Outputs will be listed here"}, wantActions: "h/l volume"},
		{name: "empty actions leave their row empty", width: 60, height: 15, left: 1, tabsLine: 7,
			r: withoutActions(base), wantContent: []string{"Outputs will be listed here"}, wantActions: ""},
		{name: "content taller than space is cut and footer stays last", width: 60, height: 15, left: 1, tabsLine: 3, r: long,
			wantContent: cut, wantActions: "h/l volume"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Split(composeScreen(size{tt.width, tt.height}, tt.r), "\n")
			checkLines(t, got, wantScreen(tt.height, tt.left, tt.tabsLine, tt.wantContent, tt.wantActions), tt.width)
		})
	}
}

func withoutActions(r regions) regions {
	r.actions = ""
	return r
}

// wantScreen spells out the rows of a screen whose block starts at column
// left, with the tabs on the row tabsLine, counted from 1: name, tabs, content,
// actions and footer in place, every other row empty.
func wantScreen(height, left, tabsLine int, content []string, actions string) []string {
	pad := spaces(left)
	want := make([]string, height)
	want[nameRow] = " Knob"
	want[tabsLine-1] = pad + "[Outputs]   Inputs"
	for i, line := range content {
		want[tabsLine+1+i] = pad + line
	}
	want[height-2] = " " + actions
	want[height-1] = " tab switch · t theme · q quit"
	return want
}

func TestComposeNotice(t *testing.T) {
	notice := []string{"Terminal too small", "Resize to at least 60×15"}

	tests := []struct {
		name          string
		width, height int
		want          []string
	}{
		{name: "50x10 centers both lines", width: 50, height: 10,
			want: []string{"", "", "", "", spaces(16) + "Terminal too small", spaces(13) + "Resize to at least 60×15", "", "", "", ""}},
		{name: "10x2 cuts lines to width", width: 10, height: 2,
			want: []string{"Terminal t", "Resize to "}},
		{name: "10x1 keeps only the first line", width: 10, height: 1,
			want: []string{"Terminal t"}},
		{name: "1x1 keeps one column", width: 1, height: 1,
			want: []string{"T"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Split(composeNotice(size{tt.width, tt.height}, notice), "\n")
			checkLines(t, got, tt.want, tt.width)
		})
	}
}

// checkLines fails when got and want differ in rows, when a row differs, or
// when a row is wider than width.
func checkLines(t *testing.T, got, want []string, width int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d", len(got), len(want))
	}
	for i := range want {
		if w := lipgloss.Width(got[i]); w > width {
			t.Errorf("line %d width = %d, want <= %d", i+1, w, width)
		}
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i+1, got[i], want[i])
		}
	}
}

func TestContentRows(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		want          int
	}{
		{name: "60x15", width: 60, height: 15, want: 8},
		{name: "80x24", width: 80, height: 24, want: 17},
		{name: "60x5 has no room", width: 60, height: 5, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (size{tt.width, tt.height}).contentRows(); got != tt.want {
				t.Errorf("contentRows() = %d, want %d", got, tt.want)
			}
		})
	}
}
