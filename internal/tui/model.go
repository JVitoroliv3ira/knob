package tui

import (
	"context"
	"errors"
	"github.com/JVitoroliv3ira/knob/internal/audio"
	tea "github.com/charmbracelet/bubbletea"
)

type DiscoverFunc func(context.Context) (audio.Snapshot, error)
type loadedMsg struct {
	snapshot audio.Snapshot
	err      error
}
type model struct {
	ctx             context.Context
	discover        DiscoverFunc
	snapshot        audio.Snapshot
	outputs, inputs []audio.Device
	tab             int
	selected        [2]int
	loading         bool
	failure         error
	width, height   int
}

func New(ctx context.Context, discover DiscoverFunc) tea.Model {
	return model{ctx: ctx, discover: discover, loading: true, selected: [2]int{-1, -1}, width: 80, height: 24}
}
func (m model) Init() tea.Cmd {
	return func() tea.Msg { s, e := m.discover(m.ctx); return loadedMsg{s, e} }
}
func (m model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.width < 1 {
			m.width = 1
		}
		if m.height < 1 {
			m.height = 1
		}
		return m, nil
	case loadedMsg:
		if !m.loading {
			return m, nil
		}
		m.loading = false
		if msg.err != nil {
			m.snapshot.BackendLabel = msg.snapshot.BackendLabel
			m.failure = msg.err
			return m, nil
		}
		m.snapshot = msg.snapshot
		for _, d := range msg.snapshot.Devices {
			if d.Direction == audio.Output {
				m.outputs = append(m.outputs, d)
			} else if d.Direction == audio.Input {
				m.inputs = append(m.inputs, d)
			}
		}
		if len(m.outputs) > 0 {
			m.selected[0] = 0
		}
		if len(m.inputs) > 0 {
			m.selected[1] = 0
		}
		return m, nil
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC || (msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == 'q') {
			return m, tea.Quit
		}
		if m.loading || m.failure != nil {
			return m, nil
		}
		switch msg.Type {
		case tea.KeyTab:
			m.tab = 1 - m.tab
		case tea.KeyRunes:
			if len(msg.Runes) == 1 {
				devices := m.outputs
				if m.tab == 1 {
					devices = m.inputs
				}
				if msg.Runes[0] == 'j' && m.selected[m.tab] < len(devices)-1 {
					m.selected[m.tab]++
				}
				if msg.Runes[0] == 'k' && m.selected[m.tab] > 0 {
					m.selected[m.tab]--
				}
			}
		}
	}
	return m, nil
}
func (m model) View() string {
	return renderSized(m.snapshot.BackendLabel, m.outputs, m.inputs, m.tab, m.selected, m.loading, m.failure, m.width, m.height, 0)
}

var _ = errors.Is
