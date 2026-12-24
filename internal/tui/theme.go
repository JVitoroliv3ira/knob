package tui

// variant is the palette in use. dark is the zero value, so a theme that
// has heard nothing from the terminal starts dark.
type variant int

const (
	dark variant = iota
	light
)

// palette holds the colors of one variant, as hex strings.
type palette struct{ background, text, accent, secondary string }

func (v variant) palette() palette {
	if v == light {
		return palette{
			background: "#FAF9FB",
			text:       "#26242C",
			accent:     "#B0245F",
			secondary:  "#5C5C66",
		}
	}
	return palette{
		background: "#1B1A20",
		text:       "#ECEAF0",
		accent:     "#FF79B0",
		secondary:  "#A0A0AB",
	}
}

// theme picks the variant. The terminal's background only sets the starting
// variant; once the user presses t (chosen), a later reply is ignored.
type theme struct {
	variant variant
	// chosen is set by toggled. A later terminal reply no longer applies.
	chosen bool
	// colors is false until the terminal reports color support. Without
	// colors, t does nothing.
	colors bool
}

// detected applies the terminal's background, unless the user already chose.
func (t theme) detected(isDark bool) theme {
	if t.chosen {
		return t
	}
	t.variant = light
	if isDark {
		t.variant = dark
	}
	return t
}

// toggled switches the variant and marks it as chosen by the user.
func (t theme) toggled() theme {
	if !t.colors {
		return t
	}
	if t.variant == dark {
		t.variant = light
	} else {
		t.variant = dark
	}
	t.chosen = true
	return t
}
