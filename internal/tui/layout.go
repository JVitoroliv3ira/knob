package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	minWidth  = 60
	minHeight = 15

	// maxBlock is the widest centered block; wider terminals keep it centered.
	maxBlock = 72
	// margin is the empty column kept on each side of the screen.
	margin = 1

	// nameRow is zero-based, like every row here.
	nameRow = 0
	// headRows counts the rows kept above the block: the name and an empty row.
	headRows = 2
	// contentOffset is the distance from the tabs to the content.
	contentOffset = 2
	// contentSpare counts the rows reserved below the content: an empty row,
	// the actions row and the footer row.
	contentSpare = 3
)

// size is the terminal size reported by Bubble Tea. The zero value means
// the terminal has not reported it yet.
type size struct{ width, height int }

func (s size) known() bool { return s.width > 0 && s.height > 0 }

// fits reports whether the screen is large enough to show its regions.
func (s size) fits() bool { return s.width >= minWidth && s.height >= minHeight }

// contentRows is the most lines the content can take.
func (s size) contentRows() int {
	return max(0, s.height-headRows-contentOffset-contentSpare)
}

// blockTop is the row of the tabs that centers the block on the screen, with
// content rows under the tabs. An odd spare row goes below. Up to contentRows,
// the block never reaches the rows kept above and below it.
func (s size) blockTop(content int) int {
	return max(0, (s.height-contentOffset-content)/2)
}

// block is a horizontal span: its first column and its width.
type block struct{ left, width int }

// centralBlock places the widest block that keeps one column of margin on
// each side, and centers it. Odd spare columns round down on the left.
func centralBlock(width int) block {
	w := max(0, min(maxBlock, width-2*margin))
	return block{left: (width - w) / 2, width: w}
}

// regions holds the texts of the screen, already styled or plain. The actions
// are the keys that work for the selected device, and may be empty.
type regions struct {
	name, tabs, content, actions, footer string
	// reserved is the least number of content rows used to center the block. A
	// shorter content leaves the rest empty below it.
	reserved int
}

// composeScreen places the regions in rows. The name, actions and footer keep
// their rows at the left margin, while the tabs and content share a block
// centered both ways. The content is cut to the rows left for it.
func composeScreen(s size, r regions) string {
	if s.width <= 0 || s.height <= 0 {
		return ""
	}

	b := centralBlock(s.width)
	rows := make([]string, s.height)
	set := func(row int, text string) {
		if row >= 0 && row < len(rows) {
			rows[row] = text
		}
	}

	set(nameRow, strings.Repeat(" ", margin)+truncate(r.name, s.width-margin))
	content := contentLines(r.content, s.contentRows())
	top := s.blockTop(max(len(content), r.reserved))
	set(top, inBlock(b, r.tabs))
	for i, line := range content {
		set(top+contentOffset+i, inBlock(b, line))
	}
	set(s.height-2, strings.Repeat(" ", margin)+truncate(r.actions, s.width-margin))
	// The footer is set last, so it wins on terminals too short for the
	// rows above it.
	set(s.height-1, strings.Repeat(" ", margin)+truncate(r.footer, s.width-margin))

	return strings.Join(rows, "\n")
}

// contentLines returns the first rows lines of content, dropping the rest.
func contentLines(content string, rows int) []string {
	if rows <= 0 {
		return nil
	}
	lines := strings.Split(content, "\n")
	if len(lines) > rows {
		lines = lines[:rows]
	}
	return lines
}

// composeNotice centers each line on its own row, with the block of lines
// centered vertically. Lines wider than the terminal are cut.
func composeNotice(s size, lines []string) string {
	if s.width <= 0 || s.height <= 0 {
		return ""
	}

	top := max(0, (s.height-len(lines))/2)
	rows := make([]string, s.height)
	for i, line := range lines {
		row := top + i
		if row >= s.height {
			break
		}
		left := max(0, (s.width-lipgloss.Width(line))/2)
		rows[row] = truncate(strings.Repeat(" ", left)+line, s.width)
	}

	return strings.Join(rows, "\n")
}

// inBlock places text at the left edge of the block, cut to its width.
func inBlock(b block, text string) string {
	return strings.Repeat(" ", b.left) + truncate(text, b.width)
}

// truncate cuts each line of text to width columns, measured as shown on the
// terminal. A zero width would mean "no limit" to Lip Gloss, so it yields "".
func truncate(text string, width int) string {
	if width <= 0 {
		return ""
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(text)
}
