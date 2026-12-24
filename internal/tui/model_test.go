package tui

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/JVitoroliv3ira/knob/internal/audio"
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
	updates := make(chan audio.Update, 1)
	updates <- audio.Update{}
	cmd := New(updates, Actions{}).Init()
	if cmd == nil {
		t.Fatal("Init() = nil, want a batch")
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		t.Fatalf("Init() message = %#v, want tea.BatchMsg", cmd())
	}

	var background, query bool
	for _, c := range batch {
		msg := c()
		if reflect.DeepEqual(msg, tea.RequestBackgroundColor()) {
			background = true
		}
		if _, ok := msg.(updateMsg); ok {
			query = true
		}
	}
	if !background {
		t.Error("batch lacks the background color request")
	}
	if !query {
		t.Error("batch lacks the wait for the device updates")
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
			_, cmd := send(New(noUpdates, Actions{}), tt.size).Update(tt.msg)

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
		{name: "opens on Outputs", wantActive: "Outputs", wantText: "Loading devices…"},
		{name: "Tab switches to Inputs", keys: []tea.Msg{tabKey}, wantActive: "Inputs", wantText: "Loading devices…"},
		{name: "second Tab returns to Outputs", keys: []tea.Msg{tabKey, tabKey}, wantActive: "Outputs", wantText: "Loading devices…"},
		{name: "h j k l change nothing", keys: []tea.Msg{key('h'), key('j'), key('k'), key('l')}, wantActive: "Outputs", wantText: "Loading devices…"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := send(New(noUpdates, Actions{}), append([]tea.Msg{resize(80, 24)}, tt.keys...)...).View().Content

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
			content := send(New(noUpdates, Actions{}), resize(80, 24), resize(59, 15), tt.size).View().Content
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
	content := send(New(noUpdates, Actions{}), resize(10, 2)).View().Content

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
			content := send(New(noUpdates, Actions{}), tt.msgs...).View().Content
			if !strings.Contains(content, tt.want) {
				t.Errorf("content = %q, want it to contain %q", content, tt.want)
			}
		})
	}
}

func TestThemeDuringNotice(t *testing.T) {
	const light = "#FAF9FB"

	m := send(New(noUpdates, Actions{}), colorProfile(colorprofile.TrueColor), backgroundMsg(true), resize(59, 15), key('t'))
	if got := hex(m.View().BackgroundColor); got != light {
		t.Errorf("background during the notice = %q, want %q right after t", got, light)
	}

	m = send(m, resize(60, 15))
	if got := hex(m.View().BackgroundColor); got != light {
		t.Errorf("background after the notice = %q, want %q to be kept", got, light)
	}
}

// noUpdates is a watch that sends nothing. Tests that need devices send an
// updateMsg instead.
var noUpdates = make(chan audio.Update)

func output(name string, isDefault bool) audio.Device {
	return audio.Device{ID: name, Name: name, Direction: audio.Output, Volume: intPtr(50), Default: boolPtr(isDefault), Muted: boolPtr(false)}
}

func input(name string, isDefault bool) audio.Device {
	return audio.Device{ID: name, Name: name, Direction: audio.Input, Volume: intPtr(50), Default: boolPtr(isDefault), Muted: boolPtr(false)}
}

// session is the screen at 80x24 once the query has answered with devices.
func session(devices ...audio.Device) []tea.Msg {
	return []tea.Msg{resize(80, 24), updateMsg{Devices: devices}}
}

// selectedName returns the name of the device marked with ❯ in content.
func selectedName(content string) string {
	for _, line := range strings.Split(ansi.Strip(content), "\n") {
		if i := strings.Index(line, "❯ "); i >= 0 {
			rest := line[i+len("❯ "):]
			return strings.TrimSpace(strings.SplitN(rest, "  ", 2)[0])
		}
	}
	return ""
}

var twoTabDevices = []audio.Device{
	output("Speakers", false),
	output("Headphones", true),
	output("TV", false),
	input("Mic A", false),
	input("Mic B", true),
}

func TestSelection(t *testing.T) {
	tests := []struct {
		name         string
		msgs         []tea.Msg
		wantSelected string
	}{
		{name: "Outputs opens on its default", wantSelected: "Headphones"},
		{name: "Inputs opens on its default", msgs: []tea.Msg{tabKey}, wantSelected: "Mic B"},
		{name: "j moves down", msgs: []tea.Msg{key('j')}, wantSelected: "TV"},
		{name: "j stops at the bottom", msgs: []tea.Msg{key('j'), key('j'), key('j')}, wantSelected: "TV"},
		{name: "k moves up", msgs: []tea.Msg{key('k')}, wantSelected: "Speakers"},
		{name: "k stops at the top", msgs: []tea.Msg{key('k'), key('k'), key('k')}, wantSelected: "Speakers"},
		{name: "kept across tab switches", msgs: []tea.Msg{key('j'), tabKey, tabKey}, wantSelected: "TV"},
		{name: "kept after resize", msgs: []tea.Msg{key('j'), resize(100, 30)}, wantSelected: "TV"},
		{name: "kept after the notice", msgs: []tea.Msg{key('j'), resize(59, 15), resize(80, 24)}, wantSelected: "TV"},
		{name: "j during the notice changes nothing", msgs: []tea.Msg{resize(59, 15), key('j'), resize(80, 24)}, wantSelected: "Headphones"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msgs := append(session(twoTabDevices...), tt.msgs...)
			content := send(New(noUpdates, Actions{}), msgs...).View().Content
			if got := selectedName(content); got != tt.wantSelected {
				t.Errorf("selected = %q, want %q", got, tt.wantSelected)
			}
		})
	}
}

func TestSelectionKeysDuringLoadingDoNothing(t *testing.T) {
	m := send(New(noUpdates, Actions{}), resize(80, 24), key('j'), key('k'), updateMsg{Devices: twoTabDevices})
	if got := selectedName(m.View().Content); got != "Headphones" {
		t.Errorf("selected = %q, want the default %q", got, "Headphones")
	}
}

func TestSelectionEmptyTabDoesNotAffectOther(t *testing.T) {
	m := send(New(noUpdates, Actions{}), append(session(output("Speakers", false), output("TV", false)),
		key('j'), tabKey, key('j'), key('k'), tabKey)...)
	if got := selectedName(m.View().Content); got != "TV" {
		t.Errorf("Outputs selected = %q, want %q kept after the empty Inputs tab", got, "TV")
	}
}

// withVolume returns d with another volume.
func withVolume(d audio.Device, volume int) audio.Device {
	d.Volume = intPtr(volume)
	return d
}

// TestUpdateReadsNext checks that every update asks for the next one, and
// that a closed channel ends the wait without a message.
func TestUpdateReadsNext(t *testing.T) {
	updates := make(chan audio.Update, 1)
	m := New(updates, Actions{})

	_, wait := m.Update(updateMsg{Devices: twoTabDevices})
	if wait == nil {
		t.Fatal("update returned no command, want the wait for the next one")
	}
	updates <- audio.Update{Err: errors.New("next")}
	if got, ok := wait().(updateMsg); !ok || got.Err == nil {
		t.Fatalf("wait returned %#v, want the next update", got)
	}

	close(updates)
	_, wait = m.Update(updateMsg{Devices: twoTabDevices})
	if msg := wait(); msg != nil {
		t.Fatalf("closed channel returned %#v, want no message", msg)
	}
}

// TestLiveUpdates checks that the screen follows each update.
func TestLiveUpdates(t *testing.T) {
	t.Run("volume change appears", func(t *testing.T) {
		m := send(New(noUpdates, Actions{}), session(output("Speakers", true))...)
		m = send(m, updateMsg{Devices: []audio.Device{withVolume(output("Speakers", true), 80)}})
		if got := ansi.Strip(m.View().Content); !strings.Contains(got, "80%") {
			t.Errorf("content lacks the new volume:\n%s", got)
		}
	})

	t.Run("connected input counts in Inputs", func(t *testing.T) {
		m := send(New(noUpdates, Actions{}), session(output("Speakers", true))...)
		if got := ansi.Strip(m.View().Content); !strings.Contains(got, "Outputs 1") || !strings.Contains(got, "Inputs 0") {
			t.Fatalf("before connecting, tabs = %q", got)
		}
		m = send(m, updateMsg{Devices: []audio.Device{output("Speakers", true), input("Mic", true)}})
		if got := ansi.Strip(m.View().Content); !strings.Contains(got, "Inputs 1") {
			t.Errorf("after connecting, tabs lack Inputs 1:\n%s", got)
		}
	})

	t.Run("change received while too small appears with the selection kept", func(t *testing.T) {
		devices := []audio.Device{output("Speakers", true), output("Headphones", false)}
		m := send(New(noUpdates, Actions{}), resize(80, 24), updateMsg{Devices: devices}, key('j'), resize(59, 15))
		m = send(m, updateMsg{Devices: []audio.Device{output("Speakers", true), withVolume(output("Headphones", false), 90)}})
		m = send(m, resize(60, 15))
		content := m.View().Content
		if got := selectedName(content); got != "Headphones" {
			t.Errorf("selected = %q, want Headphones", got)
		}
		if !strings.Contains(ansi.Strip(content), "90%") {
			t.Errorf("content lacks the change received while too small:\n%s", ansi.Strip(content))
		}
	})
}

// Interruption tests: a failed update keeps the screen the user is looking at,
// and a failure before any list is the failure screen.

// TestFailureKeepsListsUnderNotice checks that a failure keeps the lists under a
// notice, and that the notice fits in 60 columns.
func TestFailureKeepsListsUnderNotice(t *testing.T) {
	boom := errors.New("boom")
	m := send(New(noUpdates, Actions{}), resize(60, 15), updateMsg{Devices: twoTabDevices}, updateMsg{Err: boom})
	content := ansi.Strip(m.View().Content)
	first := strings.Split(content, "\n")[0]
	if !strings.Contains(first, "Knob") || !strings.Contains(first, "Updates paused · reconnecting…") {
		t.Errorf("first row = %q, want Knob and the notice", first)
	}
	if w := ansi.StringWidth(first); w > 60 {
		t.Errorf("first row is %d columns wide, want at most 60", w)
	}
	if strings.Contains(content, "Loading devices…") || !strings.Contains(content, "Speakers") {
		t.Errorf("lists are not kept:\n%s", content)
	}
}

// TestKeysMoveWhilePaused checks that the keys still move the selection while
// the notice is shown.
func TestKeysMoveWhilePaused(t *testing.T) {
	boom := errors.New("boom")
	m := send(New(noUpdates, Actions{}), resize(60, 15), updateMsg{Devices: twoTabDevices}, updateMsg{Err: boom})
	before := selectedName(m.View().Content)
	after := selectedName(send(m, key('j')).View().Content)
	if before == after {
		t.Errorf("selection stayed on %q after j", before)
	}
}

// TestFailureWithEmptyTabsShowsNotice checks that a failure with both tabs empty
// keeps the screen and shows the notice.
func TestFailureWithEmptyTabsShowsNotice(t *testing.T) {
	boom := errors.New("boom")
	m := send(New(noUpdates, Actions{}), resize(60, 15), updateMsg{Devices: nil}, updateMsg{Err: boom})
	content := ansi.Strip(m.View().Content)
	if !strings.Contains(content, "Updates paused · reconnecting…") || !strings.Contains(content, "No output devices") {
		t.Errorf("empty tabs with a notice expected:\n%s", content)
	}
}

// TestNewListRemovesNotice checks that a new list removes the notice.
func TestNewListRemovesNotice(t *testing.T) {
	boom := errors.New("boom")
	m := send(New(noUpdates, Actions{}), resize(60, 15), updateMsg{Devices: twoTabDevices}, updateMsg{Err: boom},
		updateMsg{Devices: twoTabDevices})
	if got := ansi.Strip(m.View().Content); strings.Contains(got, "Updates paused") {
		t.Errorf("notice still shown after a new list:\n%s", got)
	}
}

// TestFailureBeforeListShowsFailureScreen checks that a failure before any list
// shows the failure screen, that another cause replaces its text, and that a
// list replaces it.
func TestFailureBeforeListShowsFailureScreen(t *testing.T) {
	boom := errors.New("boom")
	m := send(New(noUpdates, Actions{}), resize(80, 24), updateMsg{Err: boom})
	if got := ansi.Strip(m.View().Content); !strings.Contains(got, "Could not read audio devices") {
		t.Fatalf("failure screen expected:\n%s", got)
	}
	m = send(m, updateMsg{Err: audio.ErrTimeout})
	if got := ansi.Strip(m.View().Content); !strings.Contains(got, "did not respond in time") {
		t.Errorf("another cause should replace the text:\n%s", got)
	}
	m = send(m, updateMsg{Devices: twoTabDevices})
	if got := ansi.Strip(m.View().Content); !strings.Contains(got, "Speakers") {
		t.Errorf("list should replace the failure:\n%s", got)
	}
}

// TestLoadingTextNeverReturns checks that the loading text does not return after
// the first update.
func TestLoadingTextNeverReturns(t *testing.T) {
	boom := errors.New("boom")
	m := send(New(noUpdates, Actions{}), resize(80, 24), updateMsg{Devices: twoTabDevices}, updateMsg{Err: boom})
	m = send(m, updateMsg{Err: boom}, updateMsg{Devices: nil}, updateMsg{Err: boom})
	if got := ansi.Strip(m.View().Content); strings.Contains(got, "Loading devices…") {
		t.Errorf("loading text shown after a list:\n%s", got)
	}
}

// TestInterruptionNoticeColor checks that the notice uses the failure color,
// and that without colors its words still say the same.
func TestInterruptionNoticeColor(t *testing.T) {
	const darkFailure = "38;2;255;128;128" // the failure color of the dark theme, #FF8080

	t.Run("colors use the failure color", func(t *testing.T) {
		m := send(New(noUpdates, Actions{}), colorProfile(colorprofile.TrueColor), backgroundMsg(true),
			resize(60, 15), updateMsg{Devices: twoTabDevices}, updateMsg{Err: errors.New("boom")})
		first := strings.Split(m.View().Content, "\n")[0]
		i := strings.Index(first, "Updates paused")
		if i < 0 || !strings.Contains(first[:i], darkFailure) {
			t.Errorf("notice is not in the failure color: %q", first)
		}
	})

	t.Run("without colors the words stay", func(t *testing.T) {
		m := send(New(noUpdates, Actions{}), colorProfile(colorprofile.ASCII),
			resize(60, 15), updateMsg{Devices: twoTabDevices}, updateMsg{Err: errors.New("boom")})
		checkNoColorSequences(t, m.View().Content)
		if !strings.Contains(ansi.Strip(m.View().Content), "Updates paused · reconnecting…") {
			t.Error("notice text missing without colors")
		}
	})
}
