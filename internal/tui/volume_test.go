package tui

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

func TestFitDelta(t *testing.T) {
	tests := []struct {
		name   string
		volume int
		delta  int
		want   int
	}{
		{name: "middle, up", volume: 76, delta: 5, want: 5},
		{name: "middle, down", volume: 76, delta: -5, want: -5},
		{name: "floor, down", volume: 0, delta: -5, want: 0},
		{name: "near floor, down", volume: 3, delta: -5, want: -3},
		{name: "near ceiling, up", volume: 148, delta: 5, want: 2},
		{name: "ceiling, up", volume: 150, delta: 5, want: 0},
		{name: "above ceiling, up", volume: 160, delta: 5, want: 0},
		{name: "above ceiling, down", volume: 160, delta: -5, want: -5},
		{name: "large up stops at ceiling", volume: 40, delta: 200, want: 110},
		{name: "large down stops at floor", volume: 40, delta: -200, want: -40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fitDelta(tt.volume, tt.delta); got != tt.want {
				t.Errorf("fitDelta(%d, %d) = %d, want %d", tt.volume, tt.delta, got, tt.want)
			}
		})
	}
}

// keyStep maps the key of a test sequence to its step: l adds 5 points and h
// removes 5.
func keyStep(t *testing.T, key string) int {
	t.Helper()
	switch key {
	case "l":
		return 5
	case "h":
		return -5
	}
	t.Fatalf("unknown key %q", key)
	return 0
}

func TestVolumeChangePressed(t *testing.T) {
	tests := []struct {
		name        string
		target      int // volume after the command already sent
		keys        string
		wantPending int
		wantTarget  int
	}{
		{name: "presses add up", target: 55, keys: "l l l", wantPending: 15, wantTarget: 70},
		{name: "presses cancel out", target: 55, keys: "l h", wantPending: 0, wantTarget: 55},
		{name: "ceiling stops the presses", target: 145, keys: "l l l", wantPending: 5, wantTarget: 150},
		{name: "h after the ceiling lowers at once", target: 145, keys: "l l l h", wantPending: 0, wantTarget: 145},
		{name: "floor stops the presses", target: 0, keys: "h h l", wantPending: 5, wantTarget: 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			change := volumeChange{target: tt.target}
			for _, key := range strings.Fields(tt.keys) {
				change = change.pressed(keyStep(t, key))
			}
			got := []int{change.pending, change.target}
			want := []int{tt.wantPending, tt.wantTarget}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("pending, target = %v, want %v", got, want)
			}
		})
	}
}

// closedUpdates is a watch that sends nothing and is already closed, so the
// wait for the next update ends at once when a command runs.
func closedUpdates() chan audio.Update {
	updates := make(chan audio.Update)
	close(updates)
	return updates
}

// fakeVolume records the changes asked for, as "id delta", and fails each one
// with err when it is set.
type fakeVolume struct {
	calls []string
	err   error
}

func (f *fakeVolume) change(id string, delta int) error {
	f.calls = append(f.calls, fmt.Sprintf("%s %+d", id, delta))
	return f.err
}

// setMuted records a mute change as "id mute" or "id unmute".
func (f *fakeVolume) setMuted(id string, muted bool) error {
	state := "unmute"
	if muted {
		state = "mute"
	}
	f.calls = append(f.calls, id+" "+state)
	return f.err
}

// setDefault records a default change as "id default", and fails it with err
// when it is set.
func (f *fakeVolume) setDefault(id string) error {
	f.calls = append(f.calls, id+" default")
	return f.err
}

func (f *fakeVolume) actions() Actions {
	return Actions{ChangeVolume: f.change, SetMuted: f.setMuted, SetDefault: f.setDefault}
}

// runCmd runs cmd and returns the messages it produces, opening batches. A nil
// message, such as the one a closed watch gives, produces nothing.
func runCmd(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		var msgs []tea.Msg
		for _, sub := range batch {
			msgs = append(msgs, runCmd(sub)...)
		}
		return msgs
	}
	if msg == nil {
		return nil
	}
	return []tea.Msg{msg}
}

// drive sends msg to m, runs the command it returns and gives back the model
// with the messages of that command. Do not use it on a command that waits for
// the timer outside a synctest bubble: the timer would take real time.
func drive(m tea.Model, msg tea.Msg) (tea.Model, []tea.Msg) {
	m, cmd := m.Update(msg)
	return m, runCmd(cmd)
}

func outputAt(name string, volume int) audio.Device {
	d := output(name, false)
	d.Volume = intPtr(volume)
	return d
}

func inputAt(name string, volume int) audio.Device {
	d := input(name, false)
	d.Volume = intPtr(volume)
	return d
}

// volumeScreen returns an 80x24 model with the devices listed and the fake
// recorder wired in.
func volumeScreen(f *fakeVolume, devices ...audio.Device) tea.Model {
	return send(New(closedUpdates(), f.actions()), session(devices...)...)
}

// actionsRow returns the row of the actions, the one above the footer.
func actionsRow(content string) string {
	lines := screenLines(content)
	return strings.TrimSpace(lines[len(lines)-2])
}

func TestVolumeKeys(t *testing.T) {
	tests := []struct {
		name   string
		volume int
		key    rune
		want   []string
	}{
		{name: "l adds 5", volume: 50, key: 'l', want: []string{"Speakers +5"}},
		{name: "h removes 5", volume: 50, key: 'h', want: []string{"Speakers -5"}},
		{name: "l near the ceiling adds the rest", volume: 148, key: 'l', want: []string{"Speakers +2"}},
		{name: "l at the ceiling asks nothing", volume: 150, key: 'l'},
		{name: "l above the ceiling asks nothing", volume: 160, key: 'l'},
		{name: "h above the ceiling lowers", volume: 160, key: 'h', want: []string{"Speakers -5"}},
		{name: "h at the floor asks nothing", volume: 0, key: 'h'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			m := volumeScreen(f, outputAt("Speakers", tt.volume))
			_, _ = drive(m, key(tt.key))
			if !reflect.DeepEqual(f.calls, tt.want) {
				t.Errorf("calls = %q, want %q", f.calls, tt.want)
			}
		})
	}
}

func TestVolumeKeysInInputsChangeGain(t *testing.T) {
	f := &fakeVolume{}
	m := volumeScreen(f, outputAt("Speakers", 50), inputAt("Mic", 40))
	m, _ = drive(m, tabKey)
	_, _ = drive(m, key('l'))
	if want := []string{"Mic +5"}; !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
}

// TestVolumeShownOnlyWhenConfirmed checks that the screen keeps the confirmed
// volume until the list shows the new one.
func TestVolumeShownOnlyWhenConfirmed(t *testing.T) {
	f := &fakeVolume{}
	m := volumeScreen(f, outputAt("Speakers", 50))
	m, msgs := drive(m, key('l'))
	if !strings.Contains(m.View().Content, "50%") {
		t.Fatal("screen changed before the list confirmed the change")
	}
	m, _ = drive(m, msgs[0])
	if !strings.Contains(m.View().Content, "50%") {
		t.Fatal("screen changed when the command ended, before the list confirmed it")
	}
	m, _ = drive(m, updateMsg{Devices: []audio.Device{outputAt("Speakers", 55)}})
	if !strings.Contains(m.View().Content, "55%") {
		t.Errorf("screen does not show the confirmed 55%%")
	}
}

// TestVolumeHeldKey checks that presses made while a command runs are sent as
// one batch once the system confirms the change.
func TestVolumeHeldKey(t *testing.T) {
	t.Run("four presses send 5, then the rest after confirmation", func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, outputAt("Speakers", 50))
		m, msgs := drive(m, key('l'))
		for range 3 {
			m, _ = drive(m, key('l'))
		}
		m, _ = m.Update(msgs[0]) // command ended, no new list yet: the timer is not run
		_, _ = drive(m, updateMsg{Devices: []audio.Device{outputAt("Speakers", 55)}})
		if want := []string{"Speakers +5", "Speakers +15"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
	t.Run("a list before the command ends releases the rest at its end", func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, outputAt("Speakers", 50))
		m, first := m.Update(key('l')) // the command is not run yet
		m, _ = drive(m, key('l'))
		m, _ = drive(m, updateMsg{Devices: []audio.Device{outputAt("Speakers", 55)}})
		_, _ = drive(m, runCmd(first)[0])
		if want := []string{"Speakers +5", "Speakers +5"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
	t.Run("a list with the same volume does not release the rest", func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, outputAt("Speakers", 50))
		m, msgs := drive(m, key('l'))
		m, _ = drive(m, key('l'))
		m, _ = m.Update(msgs[0])
		_, _ = drive(m, updateMsg{Devices: []audio.Device{outputAt("Speakers", 50)}})
		if want := []string{"Speakers +5"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
	t.Run("the rest is recalculated from the confirmed volume", func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, outputAt("Speakers", 140))
		m, msgs := drive(m, key('l'))
		for range 2 {
			m, _ = drive(m, key('l'))
		}
		m, _ = m.Update(msgs[0])
		_, _ = drive(m, updateMsg{Devices: []audio.Device{outputAt("Speakers", 147)}})
		if want := []string{"Speakers +5", "Speakers +3"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
	t.Run("an expired message of an earlier change does nothing", func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, outputAt("Speakers", 50))
		m, msgs := drive(m, key('l'))
		m, _ = m.Update(msgs[0])
		m, _ = drive(m, key('l'))
		_, _ = drive(m, volumeExpiredMsg{id: "Speakers", seq: 99})
		if want := []string{"Speakers +5"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q after a stale expiry, want %q", f.calls, want)
		}
	})
}

// TestVolumeHeldKeyWaitsForTimer checks that the rest is sent one second after
// the command ends, when the system shows no new volume. The timer runs on the
// fake clock of synctest.
func TestVolumeHeldKeyWaitsForTimer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, outputAt("Speakers", 50))
		m, msgs := drive(m, key('l'))
		m, _ = drive(m, key('l'))
		m, cmd := m.Update(msgs[0])
		_, _ = drive(m, runCmd(cmd)[0])
		if want := []string{"Speakers +5", "Speakers +5"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
}

// TestVolumeChangeFollowsDevice checks that a change keeps its device when the
// selection or the tab moves.
func TestVolumeChangeFollowsDevice(t *testing.T) {
	speakers, tv := outputAt("Speakers", 50), outputAt("TV", 50)
	t.Run("selection moves before the rest is sent", func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, speakers, tv)
		m, msgs := drive(m, key('l'))
		m, _ = drive(m, key('l'))
		m, _ = drive(m, key('j'))
		m, _ = m.Update(msgs[0])
		_, _ = drive(m, updateMsg{Devices: []audio.Device{outputAt("Speakers", 55), outputAt("TV", 50)}})
		if want := []string{"Speakers +5", "Speakers +5"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
	t.Run("tab moves before the rest is sent", func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, speakers, inputAt("Mic", 40))
		m, msgs := drive(m, key('l'))
		m, _ = drive(m, key('l'))
		m, _ = drive(m, tabKey)
		m, _ = m.Update(msgs[0])
		_, _ = drive(m, updateMsg{Devices: []audio.Device{outputAt("Speakers", 55), inputAt("Mic", 40)}})
		if want := []string{"Speakers +5", "Speakers +5"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
	t.Run("each device gets its own change at once", func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, speakers, tv)
		m, _ = drive(m, key('l'))
		m, _ = drive(m, key('j'))
		_, _ = drive(m, key('l'))
		if want := []string{"Speakers +5", "TV +5"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
	t.Run("a removed device drops its rest and its end is ignored", func(t *testing.T) {
		f := &fakeVolume{}
		m := volumeScreen(f, speakers, tv)
		m, msgs := drive(m, key('l'))
		m, _ = drive(m, key('l'))
		m, _ = drive(m, updateMsg{Devices: []audio.Device{tv}})
		m, _ = drive(m, msgs[0])
		_, _ = drive(m, updateMsg{Devices: []audio.Device{tv}})
		if want := []string{"Speakers +5"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
}

// TestVolumeUnavailable checks the cases where h and l do nothing, and the
// actions row that says which keys work.
func TestVolumeUnavailable(t *testing.T) {
	boom := errors.New("boom")
	withDevices := func(f *fakeVolume, devices ...audio.Device) tea.Model {
		return volumeScreen(f, devices...)
	}
	tests := []struct {
		name  string
		model func(f *fakeVolume) tea.Model
		want  string
	}{
		{name: "outputs", model: func(f *fakeVolume) tea.Model { return withDevices(f, outputAt("Speakers", 50)) }, want: "h/l volume · m mute · d default"},
		{name: "inputs", model: func(f *fakeVolume) tea.Model {
			m := withDevices(f, outputAt("Speakers", 50), inputAt("Mic", 40))
			m, _ = drive(m, tabKey)
			return m
		}, want: "h/l gain · m mute · d default"},
		{name: "loading", model: func(f *fakeVolume) tea.Model {
			return send(New(closedUpdates(), f.actions()), resize(80, 24))
		}},
		{name: "failure screen", model: func(f *fakeVolume) tea.Model {
			return send(New(closedUpdates(), f.actions()), resize(80, 24), updateMsg{Err: boom})
		}},
		{name: "paused", model: func(f *fakeVolume) tea.Model {
			return send(withDevices(f, outputAt("Speakers", 50)), updateMsg{Err: boom})
		}},
		{name: "empty tab", model: func(f *fakeVolume) tea.Model {
			m := withDevices(f, outputAt("Speakers", 50))
			m, _ = drive(m, tabKey)
			return m
		}},
		{name: "59x15", model: func(f *fakeVolume) tea.Model {
			return send(withDevices(f, outputAt("Speakers", 50)), resize(59, 15))
		}},
		{name: "unknown volume", model: func(f *fakeVolume) tea.Model {
			d := outputAt("Speakers", 50)
			d.Volume = nil
			return withDevices(f, d)
		}, want: "m mute · d default"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			m := tt.model(f)
			m, _ = drive(m, key('l'))
			_, _ = drive(m, key('h'))
			if tt.want == "" && len(f.calls) != 0 {
				t.Errorf("calls = %q, want none", f.calls)
			}
			content := m.View().Content
			if tt.want == "" && strings.Contains(content, "h/l") {
				t.Errorf("screen shows a volume action, want none")
			}
			if tt.want != "" && actionsRow(content) != tt.want {
				t.Errorf("actions row = %q, want %q", actionsRow(content), tt.want)
			}
		})
	}
}

// TestVolumeFailureNamesCause checks that a failed change shows its cause and
// keeps the list on screen.
func TestVolumeFailureNamesCause(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "tool not found", err: fmt.Errorf("%w: pactl", audio.ErrToolNotFound), want: "audio tool not found: pactl"},
		{name: "refused", err: fmt.Errorf("%w: pactl: No such entity", audio.ErrRefused), want: "audio service refused: pactl: No such entity"},
		{name: "timeout", err: fmt.Errorf("%w: pactl", audio.ErrTimeout), want: "audio request timed out: pactl"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{err: tt.err}
			m := volumeScreen(f, outputAt("Speakers", 50))
			m, msgs := drive(m, key('l'))
			m, _ = drive(m, msgs[0])
			lines := screenLines(m.View().Content)
			if !strings.Contains(lines[0], "Could not change volume: "+tt.want) {
				t.Errorf("first row = %q, want the failure with %q", lines[0], tt.want)
			}
			if !strings.Contains(m.View().Content, "Speakers") {
				t.Errorf("the list disappeared after the failure")
			}
		})
	}
}

// TestVolumeFailureFitsColumns checks the notice of a short cause at the
// minimum width.
func TestVolumeFailureFitsColumns(t *testing.T) {
	f := &fakeVolume{err: fmt.Errorf("%w: pactl", audio.ErrToolNotFound)}
	m := send(New(closedUpdates(), f.actions()), resize(60, 15), updateMsg{Devices: []audio.Device{outputAt("Speakers", 50)}})
	m, msgs := drive(m, key('l'))
	m, _ = drive(m, msgs[0])
	want := " Knob  Could not change volume: audio tool not found: pactl"
	if got := screenLines(m.View().Content)[0]; got != want {
		t.Errorf("first row = %q, want %q", got, want)
	}
}

// TestVolumeFailureLongCause checks that a long cause is cleaned of line breaks
// and control sequences, and cut with an ellipsis within the width.
func TestVolumeFailureLongCause(t *testing.T) {
	long := "first\nline \x1b[31mred\x1b[0m " + strings.Repeat("word ", 30)
	f := &fakeVolume{err: errors.New(long)}
	m := send(New(closedUpdates(), f.actions()), resize(60, 15), updateMsg{Devices: []audio.Device{outputAt("Speakers", 50)}})
	m, msgs := drive(m, key('l'))
	m, _ = drive(m, msgs[0])
	line := screenLines(m.View().Content)[0]
	if !strings.HasPrefix(line, " Knob  Could not change volume: first line red word") {
		t.Errorf("first row = %q, want the cleaned cause", line)
	}
	if !strings.HasSuffix(line, "…") || lipgloss.Width(line) > 60 {
		t.Errorf("first row = %q, want it cut with … within 60 columns", line)
	}
}

// TestVolumeFailureDropsLaterPresses checks that presses made while a failing
// command runs do not send another change.
func TestVolumeFailureDropsLaterPresses(t *testing.T) {
	f := &fakeVolume{err: errors.New("boom")}
	m := volumeScreen(f, outputAt("Speakers", 50))
	m, msgs := drive(m, key('l'))
	m, _ = drive(m, key('l'))
	_, _ = drive(m, msgs[0])
	if want := []string{"Speakers +5"}; !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
}

// TestVolumeFailureClearedByKey checks that the next key clears the notice,
// and that l asks for the change again.
func TestVolumeFailureClearedByKey(t *testing.T) {
	f := &fakeVolume{err: errors.New("boom")}
	m := volumeScreen(f, outputAt("Speakers", 50), outputAt("TV", 50))
	m, msgs := drive(m, key('l'))
	m, _ = drive(m, msgs[0])
	m, _ = drive(m, key('j'))
	if strings.Contains(m.View().Content, "Could not change volume") {
		t.Errorf("the notice stayed after j")
	}
	_, _ = drive(m, key('l'))
	if want := []string{"Speakers +5", "TV +5"}; !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
}

// TestVolumeFailurePaused checks that a pause replaces the notice of a failed
// change, so only the pause shows.
func TestVolumeFailurePaused(t *testing.T) {
	f := &fakeVolume{err: errors.New("boom")}
	m := volumeScreen(f, outputAt("Speakers", 50))
	m, msgs := drive(m, key('l'))
	m, _ = drive(m, msgs[0])
	m, _ = drive(m, updateMsg{Err: errors.New("lost")})
	line := screenLines(m.View().Content)[0]
	if !strings.Contains(line, "Updates paused") || strings.Contains(line, "Could not change volume") {
		t.Errorf("first row = %q, want only the pause", line)
	}
}

// TestVolumeUpdateFailureDropsRest checks that a failed update drops the
// presses still waiting, and that the command ending later sends nothing.
func TestVolumeUpdateFailureDropsRest(t *testing.T) {
	f := &fakeVolume{}
	m := volumeScreen(f, outputAt("Speakers", 50))
	m, msgs := drive(m, key('l'))
	m, _ = drive(m, key('l'))
	m, _ = drive(m, updateMsg{Err: errors.New("lost")})
	_, _ = drive(m, msgs[0])
	if want := []string{"Speakers +5"}; !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
}
