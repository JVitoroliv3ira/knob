package tui

import (
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

// maxCauseLines bounds the cause of a failure, so a long message cannot push
// the rest of the screen away.
const maxCauseLines = 3

// View draws the screen in the alternate screen. It paints the background and
// text of the theme in use, and leaves them to the terminal without color.
func (m model) View() tea.View {
	v := tea.NewView(m.content(newStyles(m.theme)))
	v.AltScreen = true
	if m.theme.colors {
		p := m.theme.variant.palette()
		v.BackgroundColor = lipgloss.Color(p.background)
		v.ForegroundColor = lipgloss.Color(p.text)
	}
	return v
}

// content is empty until the size is known, so the notice does not show by
// mistake at startup.
func (m model) content(st styles) string {
	if !m.size.known() {
		return ""
	}
	if !m.size.fits() {
		return composeNotice(m.size, m.noticeLines(st))
	}
	return composeScreen(m.size, regions{
		name:     m.nameLine(st),
		tabs:     m.tabs(st),
		content:  m.body(st),
		actions:  st.secondary.Render(m.actionsText()),
		footer:   st.secondary.Render(m.shortcuts()),
		reserved: m.reservedRows(),
	})
}

// reservedRows is the height of the tallest tab, so the block stays in place
// when the tab changes. It is zero while there is no list on the screen.
func (m model) reservedRows() int {
	if m.status != ready {
		return 0
	}
	rows := m.size.contentRows()
	return max(
		listHeight(len(m.listOf(audio.Output).devices), rows),
		listHeight(len(m.listOf(audio.Input).devices), rows),
	)
}

// nameLine is the name of the program. While updates are paused, it says so,
// in the failure color, and otherwise it shows the notice of a failed change.
// The words carry the meaning without color.
func (m model) nameLine(st styles) string {
	line := st.accent.Render("Knob")
	switch {
	case m.paused:
		line += "  " + st.failure.Render(m.text("paused"))
	case m.actionErr.err != nil:
		line += "  " + m.changeNotice(st)
	}
	return line
}

// changeNotice names the change that failed and its cause. It is cut with an
// ellipsis to fit the row beside the name.
func (m model) changeNotice(st styles) string {
	text := m.text(m.actionErr.titleID()) + ": " + cleanText(m.actionErr.err.Error())
	room := m.size.width - margin - lipgloss.Width("Knob  ")
	return st.failure.Render(ansi.Truncate(text, max(room, 0), "…"))
}

func (m model) noticeLines(st styles) []string {
	sized := func(id string, s size) string {
		return i18n.Message(m.lang, id, map[string]any{"Width": s.width, "Height": s.height})
	}
	return []string{
		st.accent.Render(m.text("notice.title")),
		st.text.Render(sized("notice.resize", size{width: minWidth, height: minHeight})),
		st.text.Render(sized("notice.current", m.size)),
		"",
		st.secondary.Render(m.shortcuts()),
	}
}

// shortcuts lists only the keys that work now. Tab and the movement keys are
// hidden while the notice is shown, movement also when the tab has at most one
// device, and t is hidden without color.
func (m model) shortcuts() string {
	parts := []string{}
	if m.canMove() {
		parts = append(parts, m.text("key.move"))
	}
	if m.size.fits() {
		parts = append(parts, m.text("key.tab"))
	}
	if m.theme.colors {
		parts = append(parts, m.text("key.theme"))
	}
	parts = append(parts, m.text("key.language"), m.text("key.quit"))
	return strings.Join(parts, " · ")
}

// canMove reports whether j and k change something on the screen now.
func (m model) canMove() bool {
	return m.status == ready && m.size.fits() && len(m.listOf(m.active).devices) > 1
}

// tabs shows the number of devices once the query has an answer. Before that,
// and on failure, the tabs stand without a number.
func (m model) tabs(st styles) string {
	return tab(m.tabLabel(audio.Output), m.active == audio.Output, st) + "   " +
		tab(m.tabLabel(audio.Input), m.active == audio.Input, st)
}

func (m model) tabLabel(d audio.Direction) string {
	name := m.text("tab.outputs")
	if d == audio.Input {
		name = m.text("tab.inputs")
	}
	if m.status != ready {
		return name
	}
	return fmt.Sprintf("%s %d", name, len(m.listOf(d).devices))
}

// tab brackets the active label and marks it with the accent. The brackets
// keep the active tab visible without color.
func tab(label string, active bool, st styles) string {
	if active {
		return st.accent.Render("[" + label + "]")
	}
	return st.secondary.Render(label)
}

// body is the content under the tabs: the loading text, the failure, the
// empty tab or the device list.
func (m model) body(st styles) string {
	width := centralBlock(m.size.width).width
	switch m.status {
	case loading:
		return st.secondary.Render(m.text("loading"))
	case failed:
		return strings.Join(failureLines(m.err, width, m.lang, st), "\n")
	}
	l := m.listOf(m.active)
	if len(l.devices) == 0 {
		return st.secondary.Render(m.text(emptyTextID(m.active)))
	}
	return listText(l, m.size.contentRows(), width, m.lang, st)
}

// emptyTextID is the ID of the text of a tab without devices.
func emptyTextID(d audio.Direction) string {
	if d == audio.Input {
		return "empty.inputs"
	}
	return "empty.outputs"
}

// listText draws the devices that fit in rows lines, each followed by an
// empty line except the last. When some are hidden, the last row says how many
// are above and below.
func listText(l list, rows, width int, lang i18n.Language, st styles) string {
	w := visibleWindow(len(l.devices), l.selected, rows)
	var lines []string
	for i := w.first; i < w.first+w.count; i++ {
		if i > w.first {
			lines = append(lines, "")
		}
		lines = append(lines, renderDevice(l.devices[i], i == l.selected, width, lang, st)...)
	}
	if label := hiddenLabel(len(l.devices), w, lang); label != "" {
		for len(lines) < rows-1 {
			lines = append(lines, "")
		}
		lines = append(lines, st.secondary.Render(label))
	}
	return strings.Join(lines, "\n")
}

// failureLines is the title of a failed query, the guidance for its cause when
// there is one, and the cause itself in at most maxCauseLines lines.
func failureLines(err error, width int, lang i18n.Language, st styles) []string {
	lines := []string{st.failure.Render(i18n.Message(lang, "failure.title", nil))}
	if id := guidanceID(err); id != "" {
		lines = append(lines, st.text.Render(i18n.Message(lang, id, nil)))
	}
	lines = append(lines, "")
	for _, line := range causeLines(err, width) {
		lines = append(lines, st.secondary.Render(line))
	}
	return lines
}

// guidanceID is the ID of the text that tells the user what to do about a known
// cause, and is empty for any other error.
func guidanceID(err error) string {
	switch {
	case errors.Is(err, audio.ErrToolNotFound):
		return "failure.install_tool"
	case errors.Is(err, audio.ErrServiceUnavailable):
		return "failure.service"
	case errors.Is(err, audio.ErrTimeout):
		return "failure.timeout"
	case errors.Is(err, audio.ErrInvalidResponse):
		return "failure.response"
	}
	return ""
}

// causeLines wraps the message of err to width, keeping at most maxCauseLines.
// The message may hold line breaks and control sequences from the system, so
// it is cleaned first.
func causeLines(err error, width int) []string {
	wrapped := ansi.Wrap(cleanText(err.Error()), width, "")
	lines := strings.Split(wrapped, "\n")
	return lines[:min(len(lines), maxCauseLines)]
}
