package tui

import (
	"context"
	"errors"
	"github.com/JVitoroliv3ira/knob/internal/audio"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestLoadedDeviceState(t *testing.T) {
	calls := 0
	m := New(context.Background(), func(context.Context) (audio.Snapshot, error) {
		calls++
		return audio.Snapshot{BackendLabel: "PipeWire", DefaultOutputID: "speakers", DefaultInputID: "desk", Devices: []audio.Device{
			{ID: "headphones", Name: "Headphones", Direction: audio.Output, LevelPercent: floatPtr(25), Muted: boolPtr(false)},
			{ID: "speakers", Name: "Speakers", Direction: audio.Output, LevelPercent: floatPtr(110), Muted: boolPtr(true)},
			{ID: "webcam", Name: "Webcam mic", Direction: audio.Input},
			{ID: "desk", Name: "Desk mic", Direction: audio.Input, LevelPercent: floatPtr(40.5), Muted: boolPtr(false)},
		}}, nil
	}).(model)
	updated, _ := m.Update(m.Init()())
	m = updated.(model)
	plain := ansi.Strip(m.View())
	for _, want := range []string{"❯ Headphones", "[Default] Speakers", "Volume: 25%", "Volume: 110%", "Unmuted", "Muted"} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing output state %q: %q", want, plain)
		}
	}
	updated, cmd := m.Update(keyRune('j'))
	m = updated.(model)
	if cmd != nil || !strings.Contains(ansi.Strip(m.View()), "❯ [Default] Speakers") || strings.Count(ansi.Strip(m.View()), "[Default]") != 1 {
		t.Errorf("focused default not rendered uniquely: %q", ansi.Strip(m.View()))
	}
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(model)
	if cmd != nil {
		t.Error("Tab returned a command")
	}
	plain = ansi.Strip(m.View())
	for _, want := range []string{"❯ Webcam mic", "[Default] Desk mic", "Gain: 40.5%", "Gain: unknown", "Mute unknown"} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing input state %q: %q", want, plain)
		}
	}
	updated, cmd = m.Update(keyRune('j'))
	m = updated.(model)
	if cmd != nil {
		t.Error("j returned a command")
	}
	updated, cmd = m.Update(tea.WindowSizeMsg{Width: 31, Height: 10})
	m = updated.(model)
	if cmd != nil || !strings.Contains(m.View(), "Terminal too small") {
		t.Errorf("small resize: %q", m.View())
	}
	updated, cmd = m.Update(tea.WindowSizeMsg{Width: 32, Height: 10})
	m = updated.(model)
	plain = ansi.Strip(m.View())
	for _, want := range []string{"Inputs (2)", "❯ [Default] Desk mic", "Gain: 40.5%", "Unmuted"} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing resized input %q: %q", want, plain)
		}
	}
	if cmd != nil || calls != 1 {
		t.Errorf("resize command=%v discovery calls=%d", cmd, calls)
	}
}

func TestListingLoadStates(t *testing.T) {
	calls := 0
	m := New(context.Background(), func(context.Context) (audio.Snapshot, error) {
		calls++
		return audio.Snapshot{BackendLabel: "PipeWire", Devices: []audio.Device{{ID: "1", Name: "A", Direction: audio.Output}, {ID: "2", Name: "B", Direction: audio.Output}, {ID: "3", Name: "C", Direction: audio.Input}}}, nil
	}).(model)
	if calls != 0 {
		t.Fatal(calls)
	}
	for _, s := range []string{"Knob", "Loading audio devices…"} {
		if !strings.Contains(m.View(), s) {
			t.Errorf("missing %q", s)
		}
	}
	msg := m.Init()().(loadedMsg)
	updated, _ := m.Update(msg)
	m = updated.(model)
	for _, s := range []string{"PipeWire", "[Outputs (2)]", "Inputs (1)", "❯ A", "B"} {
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
func TestResizePreservesTabAndSelection(t *testing.T) {
	calls := 0
	m := New(context.Background(), func(context.Context) (audio.Snapshot, error) {
		calls++
		return audio.Snapshot{Devices: []audio.Device{
			{ID: "o1", Name: "Output 1", Direction: audio.Output}, {ID: "o2", Name: "Output 2", Direction: audio.Output},
			{ID: "i1", Name: "Input 1", Direction: audio.Input}, {ID: "i2", Name: "Input 2", Direction: audio.Input},
		}}, nil
	}).(model)
	updated, _ := m.Update(m.Init()())
	m = updated.(model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = updated.(model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = updated.(model)
	if m.selected != [2]int{1, 1} {
		t.Fatalf("selections before resize: %v", m.selected)
	}
	updated, _ = m.Update(tea.WindowSizeMsg{Width: 31, Height: 10})
	m = updated.(model)
	for _, key := range []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune{'j'}}, {Type: tea.KeyRunes, Runes: []rune{'k'}}, {Type: tea.KeyTab}} {
		updated, cmd := m.Update(key)
		m = updated.(model)
		if cmd != nil {
			t.Fatal("navigation returned command")
		}
	}
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 32, Height: 10})
	m = updated.(model)
	if cmd != nil || m.tab != 1 || m.selected != [2]int{1, 1} || calls != 1 {
		t.Fatalf("tab=%d selections=%v calls=%d cmd=%v", m.tab, m.selected, calls, cmd)
	}
}

func TestDiscoveryFinishesWhileTooSmall(t *testing.T) {
	calls := 0
	m := New(context.Background(), func(context.Context) (audio.Snapshot, error) {
		calls++
		return audio.Snapshot{Devices: []audio.Device{{ID: "1", Name: "Speaker", Direction: audio.Output}}}, nil
	}).(model)
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 31, Height: 10})
	m = updated.(model)
	updated, _ = m.Update(m.Init()())
	m = updated.(model)
	if !strings.Contains(m.View(), "Terminal too small") {
		t.Fatalf("missing warning: %q", m.View())
	}
	updated, _ = m.Update(tea.WindowSizeMsg{Width: 32, Height: 10})
	m = updated.(model)
	if !strings.Contains(m.View(), "Speaker") || calls != 1 {
		t.Fatalf("result not preserved; calls=%d view=%q", calls, m.View())
	}
}

func TestListingQuitsInAllStates(t *testing.T) {
	failure := errors.New("failed")
	states := []model{
		New(context.Background(), func(context.Context) (audio.Snapshot, error) { return audio.Snapshot{}, nil }).(model),
		{failure: failure},
		{loading: false, snapshot: audio.Snapshot{Devices: []audio.Device{{ID: "1", Name: "Speaker", Direction: audio.Output}}}, outputs: []audio.Device{{ID: "1", Name: "Speaker", Direction: audio.Output}}},
		{width: 31, height: 10},
		{},
	}
	for i, m := range states {
		for _, key := range []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune{'q'}}, {Type: tea.KeyCtrlC}} {
			_, cmd := m.Update(key)
			if cmd == nil || cmd() != (tea.QuitMsg{}) {
				t.Errorf("state %d key %v must quit", i, key)
			}
		}
	}
}
