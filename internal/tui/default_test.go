package tui

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// outputs are three outputs, Alpha being the default, and inputs are two
// inputs, Mic One being the default.
func outputs() []audio.Device {
	return []audio.Device{output("Alpha", true), output("Bravo", false), output("Charlie", false)}
}

func inputs() []audio.Device {
	return []audio.Device{input("Mic One", true), input("Mic Two", false)}
}

// dscript plays keys, list updates and command ends on a screen, in order, as
// script does for mute. Its list steps name the device that is the default
// ("show:Bravo") or the device the system drops ("gone:Bravo").
//
//	"d", "j", "k", "tab"  a key press; its command runs at once and its end is queued
//	"end"                 the oldest command ends and nothing new is sent
//	"end+"                the oldest command ends and the command it asks for runs
//	"expire"              the confirmation wait of the active tab passes
//	"show:ID"             the system lists ID as the default of its direction
//	"gone:ID"             the system lists the devices without ID
type dscript struct {
	m       tea.Model
	devices []audio.Device
	queue   []tea.Msg
}

func newDScript(f *fakeVolume, devices ...audio.Device) *dscript {
	return &dscript{m: volumeScreen(f, devices...), devices: devices}
}

func (s *dscript) play(steps ...string) {
	for _, step := range steps {
		switch {
		case step == "d", step == "j", step == "k", step == "tab":
			var msgs []tea.Msg
			s.m, msgs = drive(s.m, stepKey(step))
			s.queue = append(s.queue, msgs...)
		case step == "end":
			s.m, _ = s.m.Update(s.pop())
		case step == "end+":
			var msgs []tea.Msg
			s.m, msgs = drive(s.m, s.pop())
			s.queue = append(s.queue, msgs...)
		case step == "expire":
			active := s.m.(model).active
			seq := s.m.(model).defaults[active].seq
			s.m, _ = s.m.Update(defaultExpiredMsg{direction: active, seq: seq})
		case strings.HasPrefix(step, "show:"):
			s.devices = s.showing(strings.TrimPrefix(step, "show:"))
			s.m, _ = drive(s.m, updateMsg{Devices: s.devices})
		case strings.HasPrefix(step, "gone:"):
			s.devices = s.without(strings.TrimPrefix(step, "gone:"))
			s.m, _ = drive(s.m, updateMsg{Devices: s.devices})
		default:
			panic("unknown step " + step)
		}
	}
}

func (s *dscript) pop() tea.Msg {
	msg := s.queue[0]
	s.queue = s.queue[1:]
	return msg
}

// showing returns the devices with id as the default of its direction.
func (s *dscript) showing(id string) []audio.Device {
	var direction audio.Direction
	for _, d := range s.devices {
		if d.ID == id {
			direction = d.Direction
		}
	}
	var devices []audio.Device
	for _, d := range s.devices {
		if d.Direction == direction {
			d.Default = boolPtr(d.ID == id)
		}
		devices = append(devices, d)
	}
	return devices
}

// without returns the devices minus the one named id.
func (s *dscript) without(id string) []audio.Device {
	var devices []audio.Device
	for _, d := range s.devices {
		if d.ID != id {
			devices = append(devices, d)
		}
	}
	return devices
}

// rowOf returns the screen row that shows the device named name.
func rowOf(content, name string) string {
	for _, line := range screenLines(content) {
		if strings.Contains(line, name) {
			return line
		}
	}
	return ""
}

func TestDefaultKey(t *testing.T) {
	tests := []struct {
		name    string
		devices []audio.Device
		steps   []string
		want    []string
	}{
		{name: "d on another output asks for it", devices: outputs(), steps: []string{"j", "d"}, want: []string{"Bravo default"}},
		{name: "d on an input asks only for it", devices: append(outputs(), inputs()...), steps: []string{"tab", "j", "d"},
			want: []string{"Mic Two default"}},
		{name: "d on the default asks nothing", devices: outputs(), steps: []string{"d"}},
		{name: "unknown default asks for the selected", devices: []audio.Device{output("Alpha", false), output("Bravo", false)},
			steps: []string{"j", "d"}, want: []string{"Bravo default"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			s := newDScript(f, tt.devices...)
			s.play(tt.steps...)
			if !reflect.DeepEqual(f.calls, tt.want) {
				t.Errorf("calls = %q, want %q", f.calls, tt.want)
			}
		})
	}
}

// TestDefaultShownOnlyWhenConfirmed checks that the default mark moves only
// when the list shows the new default, and that the selection stays put.
func TestDefaultShownOnlyWhenConfirmed(t *testing.T) {
	f := &fakeVolume{}
	s := newDScript(f, outputs()...)
	s.play("j", "d", "end")
	if !strings.Contains(rowOf(s.m.View().Content, "Alpha"), "default") {
		t.Fatal("Alpha lost its mark before the list confirmed Bravo")
	}
	if strings.Contains(rowOf(s.m.View().Content, "Bravo"), "default") {
		t.Fatal("Bravo was marked before the list confirmed it")
	}
	s.play("show:Bravo")
	if !strings.Contains(rowOf(s.m.View().Content, "Bravo"), "default") {
		t.Error("Bravo is not marked after the list confirmed it")
	}
	if got := selectedName(s.m.View().Content); got != "Bravo" {
		t.Errorf("selected = %q, want Bravo", got)
	}
}

// TestDefaultRepeatedKeys checks that presses made while a command runs or
// waits for confirmation end in the last device asked for.
func TestDefaultRepeatedKeys(t *testing.T) {
	tests := []struct {
		name  string
		steps []string
		want  []string
	}{
		{name: "two devices, the command ends and sends the last", steps: []string{"j", "d", "j", "d", "end+"},
			want: []string{"Bravo default", "Charlie default"}},
		{name: "back to the first device ends on it", steps: []string{"j", "d", "j", "d", "k", "d", "end"},
			want: []string{"Bravo default"}},
		{name: "back to the default sends it at the end", steps: []string{"j", "d", "k", "d", "end+"},
			want: []string{"Bravo default", "Alpha default"}},
		{name: "press after an unconfirmed end uses the new device", steps: []string{"j", "d", "end", "k", "d"},
			want: []string{"Bravo default", "Alpha default"}},
		{name: "the same device twice asks once", steps: []string{"j", "d", "d"}, want: []string{"Bravo default"}},
		{name: "press after the timer reads the screen", steps: []string{"j", "d", "end", "expire", "d"},
			want: []string{"Bravo default", "Bravo default"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			s := newDScript(f, outputs()...)
			s.play(tt.steps...)
			if !reflect.DeepEqual(f.calls, tt.want) {
				t.Errorf("calls = %q, want %q", f.calls, tt.want)
			}
		})
	}
}

func TestDefaultFollowsDevice(t *testing.T) {
	both := append(outputs(), inputs()...)
	tests := []struct {
		name    string
		devices []audio.Device
		steps   []string
		want    []string
	}{
		{name: "output and input change at once", devices: both,
			steps: []string{"j", "d", "tab", "j", "d"}, want: []string{"Bravo default", "Mic Two default"}},
		{name: "a dropped device that was not sent is discarded", devices: outputs(),
			steps: []string{"j", "d", "j", "d", "gone:Charlie", "end"}, want: []string{"Bravo default"}},
		{name: "a sent device that is dropped ends the change", devices: outputs(),
			steps: []string{"j", "d", "gone:Bravo", "d"}, want: []string{"Bravo default", "Charlie default"}},
		{name: "a sent device dropped sends the device still wanted", devices: outputs(),
			steps: []string{"j", "d", "j", "d", "gone:Bravo", "end+"}, want: []string{"Bravo default", "Charlie default"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			s := newDScript(f, tt.devices...)
			s.play(tt.steps...)
			if !reflect.DeepEqual(f.calls, tt.want) {
				t.Errorf("calls = %q, want %q", f.calls, tt.want)
			}
		})
	}
}

// TestDefaultUnavailable checks the cases where d does nothing.
func TestDefaultUnavailable(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		model func(f *fakeVolume) tea.Model
	}{
		{name: "loading", model: func(f *fakeVolume) tea.Model {
			return send(New(closedUpdates(), f.actions()), resize(80, 24))
		}},
		{name: "failure screen", model: func(f *fakeVolume) tea.Model {
			return send(New(closedUpdates(), f.actions()), resize(80, 24), updateMsg{Err: boom})
		}},
		{name: "paused", model: func(f *fakeVolume) tea.Model {
			return send(volumeScreen(f, outputs()...), updateMsg{Err: boom})
		}},
		{name: "empty tab", model: func(f *fakeVolume) tea.Model {
			m := volumeScreen(f, outputs()...)
			m, _ = drive(m, tabKey)
			return m
		}},
		{name: "59x15", model: func(f *fakeVolume) tea.Model {
			return send(volumeScreen(f, outputs()...), resize(59, 15))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			_, _ = drive(tt.model(f), key('d'))
			if len(f.calls) != 0 {
				t.Errorf("calls = %q, want none", f.calls)
			}
		})
	}
}

// TestDefaultActionsLine checks that d default is the last key of the row, and
// that it hides for the device that is the default or is being made default.
func TestDefaultActionsLine(t *testing.T) {
	tests := []struct {
		name    string
		devices []audio.Device
		steps   []string
		want    string
	}{
		{name: "not the default", devices: outputs(), steps: []string{"j"}, want: "h/l volume · m mute · d default"},
		{name: "the default", devices: outputs(), want: "h/l volume · m mute"},
		{name: "unknown default", devices: []audio.Device{output("Alpha", false)}, want: "h/l volume · m mute · d default"},
		{name: "device being made default", devices: outputs(), steps: []string{"j", "d"}, want: "h/l volume · m mute"},
		{name: "volume and mute unknown, not the default", devices: []audio.Device{withUnknown(output("Alpha", false))}, want: "d default"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newDScript(&fakeVolume{}, tt.devices...)
			s.play(tt.steps...)
			if got := actionsRow(s.m.View().Content); got != tt.want {
				t.Errorf("actions row = %q, want %q", got, tt.want)
			}
		})
	}
}

// withUnknown returns d with unknown volume and mute.
func withUnknown(d audio.Device) audio.Device {
	d.Volume = nil
	d.Muted = nil
	return d
}

// TestDefaultActionsLineFits checks that the longest row fits the minimum width.
func TestDefaultActionsLineFits(t *testing.T) {
	f := &fakeVolume{}
	devices := []audio.Device{input("Mic One", true), input("Mic Two", false)}
	m := send(New(closedUpdates(), f.actions()), resize(60, 15), updateMsg{Devices: devices})
	m, _ = drive(m, tabKey)
	m, _ = drive(m, key('j'))
	row := screenLines(m.View().Content)[len(screenLines(m.View().Content))-2]
	want := " h/l gain · m mute · d default"
	if got := strings.TrimRight(row, " "); got != want {
		t.Errorf("actions row = %q, want %q", got, want)
	}
	if w := lipgloss.Width(row); w > minWidth {
		t.Errorf("actions row is %d columns, want at most %d", w, minWidth)
	}
}

// TestDefaultFailure checks the notice of a failed default change, and that
// the presses after it send nothing.
func TestDefaultFailure(t *testing.T) {
	t.Run("causes are named", func(t *testing.T) {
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
				s := newDScript(f, outputs()...)
				s.play("j", "d", "end")
				if line := screenLines(s.m.View().Content)[0]; !strings.Contains(line, "Could not set default: "+tt.want) {
					t.Errorf("first row = %q, want the failure with %q", line, tt.want)
				}
			})
		}
	})
	t.Run("presses after a failed command send nothing", func(t *testing.T) {
		f := &fakeVolume{err: errors.New("boom")}
		s := newDScript(f, outputs()...)
		s.play("j", "d", "j", "d", "end")
		if want := []string{"Bravo default"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
	t.Run("the next key clears the notice", func(t *testing.T) {
		f := &fakeVolume{err: errors.New("boom")}
		s := newDScript(f, outputs()...)
		s.play("j", "d", "end", "k")
		if strings.Contains(s.m.View().Content, "Could not set default") {
			t.Error("the notice stayed after a key")
		}
	})
}
