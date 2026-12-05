package tui

import (
	"context"
	"github.com/JVitoroliv3ira/knob/internal/audio"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
)

func TestListingLoadStates(t *testing.T) {
	calls := 0
	m := New(context.Background(), func(context.Context) (audio.Snapshot, error) {
		calls++
		return audio.Snapshot{BackendLabel: "PipeWire", Devices: []audio.Device{{ID: "1", Name: "A", Direction: audio.Output}, {ID: "2", Name: "B", Direction: audio.Output}, {ID: "3", Name: "C", Direction: audio.Input}}}, nil
	}).(model)
	if calls != 0 {
		t.Fatal(calls)
	}
	for _, s := range []string{"knob", "Backend unavailable", "Loading audio devices…"} {
		if !strings.Contains(m.View(), s) {
			t.Errorf("missing %q", s)
		}
	}
	msg := m.Init()().(loadedMsg)
	updated, _ := m.Update(msg)
	m = updated.(model)
	for _, s := range []string{"PipeWire", "[ Outputs (2) ]", "Inputs (1)", "❯ A", "B"} {
		if !strings.Contains(m.View(), s) {
			t.Errorf("missing %q in %s", s, m.View())
		}
	}
}
func TestListingTabNavigation(t *testing.T) {
	m := New(context.Background(), func(context.Context) (audio.Snapshot, error) {
		return audio.Snapshot{Devices: []audio.Device{{ID: "x", Name: "Same", Direction: audio.Output}, {ID: "y", Name: "Same", Direction: audio.Output}}}, nil
	}).(model)
	updated, _ := m.Update(m.Init()())
	m = updated.(model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = updated.(model)
	if m.selected[0] != 1 {
		t.Fatal(m.selected)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = updated.(model)
	if m.selected[0] != 1 {
		t.Fatal(m.selected)
	}
}
func TestListingQuitsInAllStates(t *testing.T) {
	m := New(context.Background(), func(context.Context) (audio.Snapshot, error) { return audio.Snapshot{}, nil }).(model)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("q must quit")
	}
}
