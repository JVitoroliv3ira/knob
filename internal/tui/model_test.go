package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestViewShowsNameAndQuitShortcut(t *testing.T) {
	view := New().View()

	if !strings.Contains(view.Content, "Knob") {
		t.Errorf("view content = %q, want it to contain %q", view.Content, "Knob")
	}
	if !strings.Contains(view.Content, "q quit") {
		t.Errorf("view content = %q, want it to contain %q", view.Content, "q quit")
	}
	if !view.AltScreen {
		t.Error("view.AltScreen = false, want true")
	}
}

func TestQuitKeys(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.Msg
		want bool
	}{
		{name: "q quits", msg: tea.KeyPressMsg{Code: 'q', Text: "q"}, want: true},
		{name: "ctrl+c quits", msg: tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}, want: true},
		{name: "other key does not quit", msg: tea.KeyPressMsg{Code: 'x', Text: "x"}, want: false},
		{name: "resize does not quit", msg: tea.WindowSizeMsg{Width: 1, Height: 1}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cmd := New().Update(tt.msg)

			got := false
			if cmd != nil {
				_, got = cmd().(tea.QuitMsg)
			}
			if got != tt.want {
				t.Errorf("quit = %v, want %v", got, tt.want)
			}
		})
	}
}
