package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestInitialViewShowsApplicationName(t *testing.T) {
	if !strings.Contains(New().View(), "Knob") {
		t.Fatal("initial view does not contain application name")
	}
}

func TestUpdateKeyboard(t *testing.T) {
	tests := []struct {
		name     string
		key      tea.KeyMsg
		wantQuit bool
	}{
		{
			name:     "q quits",
			key:      tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}},
			wantQuit: true,
		},
		{
			name:     "ctrl+c quits",
			key:      tea.KeyMsg{Type: tea.KeyCtrlC},
			wantQuit: true,
		},
		{
			name: "other key does not quit",
			key:  tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, command := New().Update(test.key)
			if test.wantQuit {
				if command == nil {
					t.Fatal("expected quit command, got nil")
				}
				if _, ok := command().(tea.QuitMsg); !ok {
					t.Fatal("expected command to return tea.QuitMsg")
				}
				return
			}
			if command != nil {
				t.Fatal("expected nil command for unbound key")
			}
		})
	}
}
