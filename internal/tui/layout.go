package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const (
	minimumWidth  = 32
	minimumHeight = 10
)

type frameLayout struct {
	width, height int
	panelWidth    int
}

func layoutFor(width, height int) frameLayout {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	panelWidth := width
	if panelWidth > 72 {
		panelWidth = 72
	}
	return frameLayout{width: width, height: height, panelWidth: panelWidth}
}

func (l frameLayout) tooSmall() bool { return l.width < minimumWidth || l.height < minimumHeight }

func (l frameLayout) bodyRows(header, footer string) int {
	rows := l.height - strings.Count(header, "\n") - strings.Count(footer, "\n") - 2
	if rows < 0 {
		return 0
	}
	return rows
}

func renderFrame(l frameLayout, header, body, footer string) string {
	if l.width < 1 || l.height < 1 {
		l = layoutFor(l.width, l.height)
	}
	if l.tooSmall() {
		if l.width == 1 && l.height == 1 {
			return "!"
		}
		return fit(fmt.Sprintf("Terminal too small (min %d×%d)", minimumWidth, minimumHeight), l.width)
	}
	pad := (l.width - l.panelWidth) / 2
	left := strings.Repeat(" ", pad)
	regionWidth := l.panelWidth
	lines := make([]string, l.height)
	content := strings.Split(header, "\n")
	bodyLines := strings.Split(body, "\n")
	if body == "" {
		bodyLines = nil
	}
	footerLines := strings.Split(footer, "\n")
	for i, line := range content {
		if i < l.height {
			lines[i] = fit(line, l.width)
		}
	}
	bodyBudget := l.bodyRows(header, footer)
	gap := bodyBudget - len(bodyLines)
	if gap < 0 {
		gap = 0
	}
	topGap := gap / 2
	start := len(content) + topGap
	for i, line := range bodyLines {
		row := start + i
		if row >= l.height-len(footerLines) {
			break
		}
		lines[row] = left + fit(line, regionWidth)
	}
	for i, line := range footerLines {
		row := l.height - len(footerLines) + i
		if row >= 0 && row < l.height {
			lines[row] = fit(line, l.width)
		}
	}
	for i := range lines {
		if lines[i] == "" {
			lines[i] = strings.Repeat(" ", l.width)
		} else {
			lines[i] += strings.Repeat(" ", max(0, l.width-ansi.StringWidth(lines[i])))
		}
	}
	return strings.Join(lines, "\n")
}
