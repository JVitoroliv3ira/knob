package tui

import (
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// send applies msgs to m in order and returns the resulting model.
func send(m tea.Model, msgs ...tea.Msg) tea.Model {
	for _, msg := range msgs {
		m, _ = m.Update(msg)
	}
	return m
}

func key(code rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Text: string(code)} }

var tabKey = tea.KeyPressMsg{Code: tea.KeyTab}

func resize(width, height int) tea.WindowSizeMsg {
	return tea.WindowSizeMsg{Width: width, Height: height}
}

func TestInitRequestsBackground(t *testing.T) {
	cmd := New().Init()
	if cmd == nil {
		t.Fatal("Init() = nil, want the background color request")
	}
	if got, want := cmd(), tea.RequestBackgroundColor(); !reflect.DeepEqual(got, want) {
		t.Errorf("Init() message = %#v, want %#v", got, want)
	}
}

func TestQuitKeys(t *testing.T) {
	q := key('q')
	ctrlC := tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}

	tests := []struct {
		name string
		size tea.WindowSizeMsg
		msg  tea.Msg
		want bool
	}{
		{name: "q quits at 80x24", size: resize(80, 24), msg: q, want: true},
		{name: "ctrl+c quits at 80x24", size: resize(80, 24), msg: ctrlC, want: true},
		{name: "q quits with the notice at 59x15", size: resize(59, 15), msg: q, want: true},
		{name: "ctrl+c quits with the notice at 59x15", size: resize(59, 15), msg: ctrlC, want: true},
		{name: "other key does not quit", size: resize(80, 24), msg: key('x'), want: false},
		{name: "resize does not quit", size: resize(80, 24), msg: resize(1, 1), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cmd := send(New(), tt.size).Update(tt.msg)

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

func TestTabs(t *testing.T) {
	tests := []struct {
		name       string
		keys       []tea.Msg
		wantActive string
		wantText   string
	}{
		{name: "opens on Outputs", wantActive: "Outputs", wantText: "Outputs will be listed here"},
		{name: "Tab switches to Inputs", keys: []tea.Msg{tabKey}, wantActive: "Inputs", wantText: "Inputs will be listed here"},
		{name: "second Tab returns to Outputs", keys: []tea.Msg{tabKey, tabKey}, wantActive: "Outputs", wantText: "Outputs will be listed here"},
		{name: "h j k l change nothing", keys: []tea.Msg{key('h'), key('j'), key('k'), key('l')}, wantActive: "Outputs", wantText: "Outputs will be listed here"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := send(New(), append([]tea.Msg{resize(80, 24)}, tt.keys...)...).View().Content

			if !strings.Contains(content, "["+tt.wantActive+"]") {
				t.Errorf("content = %q, want the active tab %q in brackets", content, "["+tt.wantActive+"]")
			}
			other := map[string]string{"Outputs": "Inputs", "Inputs": "Outputs"}[tt.wantActive]
			if strings.Contains(content, "["+other+"]") {
				t.Errorf("content = %q, want the inactive tab %q without brackets", content, other)
			}
			if !strings.Contains(content, tt.wantText) {
				t.Errorf("content = %q, want it to contain %q", content, tt.wantText)
			}
		})
	}
}

func TestSizeNotice(t *testing.T) {
	tests := []struct {
		name string
		size tea.WindowSizeMsg
		want []string
	}{
		{name: "59x15 shows the notice", size: resize(59, 15),
			want: []string{"Terminal too small", "Resize to at least 60×15", "Current size: 59×15"}},
		{name: "60x14 shows the notice", size: resize(60, 14),
			want: []string{"Terminal too small", "Resize to at least 60×15", "Current size: 60×14"}},
		{name: "shrinking updates the current size", size: resize(50, 12),
			want: []string{"Current size: 50×12"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := send(New(), resize(80, 24), resize(59, 15), tt.size).View().Content
			for _, want := range tt.want {
				if !strings.Contains(content, want) {
					t.Errorf("content = %q, want it to contain %q", content, want)
				}
			}
			if strings.Contains(content, "Knob") {
				t.Errorf("content = %q, want no name while the notice is shown", content)
			}
		})
	}
}

func TestNoticeInTinyTerminal(t *testing.T) {
	content := send(New(), resize(10, 2)).View().Content

	lines := strings.Split(content, "\n")
	if len(lines) > 2 {
		t.Errorf("got %d lines, want at most 2", len(lines))
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w > 10 {
			t.Errorf("line %d width = %d, want at most 10", i+1, w)
		}
	}
}

func TestNoticeKeepsTabAndSize(t *testing.T) {
	tests := []struct {
		name string
		msgs []tea.Msg
		want string
	}{
		{name: "Tab during the notice changes nothing",
			msgs: []tea.Msg{resize(80, 24), resize(59, 15), tabKey, resize(60, 15)},
			want: "[Outputs]"},
		{name: "Inputs stays active after the notice",
			msgs: []tea.Msg{resize(80, 24), tabKey, resize(59, 15), resize(60, 15)},
			want: "[Inputs]"},
		{name: "resizing inside the notice keeps the tab",
			msgs: []tea.Msg{resize(80, 24), tabKey, resize(59, 15), resize(50, 12), resize(60, 15)},
			want: "[Inputs]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := send(New(), tt.msgs...).View().Content
			if !strings.Contains(content, tt.want) {
				t.Errorf("content = %q, want it to contain %q", content, tt.want)
			}
		})
	}
}

func TestThemeDuringNotice(t *testing.T) {
	const light = "#FAF9FB"

	m := send(New(), colorProfile(colorprofile.TrueColor), backgroundMsg(true), resize(59, 15), key('t'))
	if got := hex(m.View().BackgroundColor); got != light {
		t.Errorf("background during the notice = %q, want %q right after t", got, light)
	}

	m = send(m, resize(60, 15))
	if got := hex(m.View().BackgroundColor); got != light {
		t.Errorf("background after the notice = %q, want %q to be kept", got, light)
	}
}
