package tui

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/JVitoroliv3ira/knob/internal/audio"
)

// mutedSpeakers is the Speakers output with a known mute state.
func mutedSpeakers(muted bool) audio.Device {
	d := outputAt("Speakers", 50)
	d.Muted = boolPtr(muted)
	return d
}

// script plays keys, list updates and command ends on a model, in order. The
// messages of the commands it runs wait in a queue until an "end" step takes
// them, so a test decides when each command ends.
type script struct {
	m       tea.Model
	devices []audio.Device
	queue   []tea.Msg
}

// play runs the steps in order. Each step is one of:
//
//	"m", "l", "h", "j", "tab"  a key press; its command runs at once and its end is queued
//	"end"                      the oldest command ends and nothing new is sent
//	"end+"                     the oldest command ends and the command it asks for runs
//	"muted", "unmuted"         the system lists Speakers with that mute state
//	"gone"                     the system lists the other devices only, without Speakers
//	"expire"                   the confirmation wait of Speakers passes
func (s *script) play(steps ...string) {
	for _, step := range steps {
		switch step {
		case "m", "l", "h", "j", "tab":
			var msgs []tea.Msg
			s.m, msgs = drive(s.m, stepKey(step))
			s.queue = append(s.queue, msgs...)
		case "end":
			s.m, _ = s.m.Update(s.pop())
		case "end+":
			var msgs []tea.Msg
			s.m, msgs = drive(s.m, s.pop())
			s.queue = append(s.queue, msgs...)
		case "muted", "unmuted":
			s.m, _ = drive(s.m, updateMsg{Devices: s.listWith(mutedSpeakers(step == "muted"))})
		case "gone":
			s.m, _ = drive(s.m, updateMsg{Devices: s.without("Speakers")})
		case "expire":
			seq := s.m.(model).mutes["Speakers"].seq
			s.m, _ = s.m.Update(muteExpiredMsg{id: "Speakers", seq: seq})
		default:
			panic("unknown step " + step)
		}
	}
}

func stepKey(step string) tea.Msg {
	if step == "tab" {
		return tabKey
	}
	return key(rune(step[0]))
}

func (s *script) pop() tea.Msg {
	msg := s.queue[0]
	s.queue = s.queue[1:]
	return msg
}

// listWith returns the devices of the script with Speakers replaced by d.
func (s *script) listWith(d audio.Device) []audio.Device {
	var devices []audio.Device
	for _, x := range s.devices {
		if x.ID == d.ID {
			x = d
		}
		devices = append(devices, x)
	}
	return devices
}

// without returns the devices of the script minus the one named id.
func (s *script) without(id string) []audio.Device {
	var devices []audio.Device
	for _, x := range s.devices {
		if x.ID != id {
			devices = append(devices, x)
		}
	}
	return devices
}

// newScript starts a screen with devices listed and a fake recorder.
func newScript(f *fakeVolume, devices ...audio.Device) *script {
	return &script{m: volumeScreen(f, devices...), devices: devices}
}

func TestMuteKey(t *testing.T) {
	tests := []struct {
		name    string
		devices []audio.Device
		steps   []string
		want    []string
	}{
		{name: "device with sound is muted", devices: []audio.Device{mutedSpeakers(false)}, steps: []string{"m"}, want: []string{"Speakers mute"}},
		{name: "muted device is unmuted", devices: []audio.Device{mutedSpeakers(true)}, steps: []string{"m"}, want: []string{"Speakers unmute"}},
		{name: "input is muted with its own ID", devices: []audio.Device{outputAt("Speakers", 50), inputAt("Mic", 40)}, steps: []string{"tab", "m"}, want: []string{"Mic mute"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			s := newScript(f, tt.devices...)
			s.play(tt.steps...)
			if !reflect.DeepEqual(f.calls, tt.want) {
				t.Errorf("calls = %q, want %q", f.calls, tt.want)
			}
		})
	}
}

// TestMuteShownOnlyWhenConfirmed checks that the screen shows the muted state
// only once the list says so.
func TestMuteShownOnlyWhenConfirmed(t *testing.T) {
	f := &fakeVolume{}
	s := newScript(f, mutedSpeakers(false))
	s.play("m", "end")
	if strings.Contains(s.m.View().Content, "muted") {
		t.Fatal("screen shows muted before the list confirmed it")
	}
	s.play("muted")
	if !strings.Contains(s.m.View().Content, "muted") {
		t.Error("screen does not show muted after the list confirmed it")
	}
}

// TestMuteRepeatedKeys checks that presses made while a command runs or waits
// for confirmation end in the state of the last press.
func TestMuteRepeatedKeys(t *testing.T) {
	tests := []struct {
		name  string
		steps []string
		want  []string
	}{
		{name: "two presses, the command ends and sends the last", steps: []string{"m", "m", "end+"}, want: []string{"Speakers mute", "Speakers unmute"}},
		{name: "three presses end on the first state", steps: []string{"m", "m", "m", "end"}, want: []string{"Speakers mute"}},
		{name: "press after an unconfirmed end inverts the pending state", steps: []string{"m", "end", "m"}, want: []string{"Speakers mute", "Speakers unmute"}},
		{name: "press after the list shows the state", steps: []string{"m", "end", "muted", "m"}, want: []string{"Speakers mute", "Speakers unmute"}},
		{name: "list before the end ends the change", steps: []string{"m", "muted", "end", "m"}, want: []string{"Speakers mute", "Speakers unmute"}},
		{name: "press after the timer reads the screen", steps: []string{"m", "end", "expire", "m"}, want: []string{"Speakers mute", "Speakers mute"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			s := newScript(f, mutedSpeakers(false))
			s.play(tt.steps...)
			if !reflect.DeepEqual(f.calls, tt.want) {
				t.Errorf("calls = %q, want %q", f.calls, tt.want)
			}
		})
	}
}

func TestMuteFollowsDevice(t *testing.T) {
	tests := []struct {
		name    string
		devices []audio.Device
		steps   []string
		want    []string
	}{
		{name: "selection moves before the end", devices: []audio.Device{mutedSpeakers(false), outputAt("TV", 50)},
			steps: []string{"m", "m", "j", "end+"}, want: []string{"Speakers mute", "Speakers unmute"}},
		{name: "tab moves before the end", devices: []audio.Device{mutedSpeakers(false), inputAt("Mic", 40)},
			steps: []string{"m", "m", "tab", "end+"}, want: []string{"Speakers mute", "Speakers unmute"}},
		{name: "a removed device gets no further request", devices: []audio.Device{mutedSpeakers(false), outputAt("TV", 50)},
			steps: []string{"m", "m", "gone", "end+"}, want: []string{"Speakers mute"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			s := newScript(f, tt.devices...)
			s.play(tt.steps...)
			if !reflect.DeepEqual(f.calls, tt.want) {
				t.Errorf("calls = %q, want %q", f.calls, tt.want)
			}
		})
	}
}

// TestMuteWithVolume checks that mute and volume changes of one device do not
// wait for each other.
func TestMuteWithVolume(t *testing.T) {
	tests := []struct {
		name  string
		steps []string
		want  []string
	}{
		{name: "l and m go at once", steps: []string{"l", "m"}, want: []string{"Speakers +5", "Speakers mute"}},
		{name: "a list that changes only the mute keeps the rest of the volume", steps: []string{"l", "l", "m", "muted", "end"},
			want: []string{"Speakers +5", "Speakers mute"}},
		{name: "the volume end does not send another mute", steps: []string{"l", "m", "m", "end"},
			want: []string{"Speakers +5", "Speakers mute"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			s := newScript(f, mutedSpeakers(false))
			s.play(tt.steps...)
			if !reflect.DeepEqual(f.calls, tt.want) {
				t.Errorf("calls = %q, want %q", f.calls, tt.want)
			}
		})
	}
}

// TestMuteUnavailable checks the cases where m does nothing.
func TestMuteUnavailable(t *testing.T) {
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
			return send(volumeScreen(f, mutedSpeakers(false)), updateMsg{Err: boom})
		}},
		{name: "empty tab", model: func(f *fakeVolume) tea.Model {
			m := volumeScreen(f, mutedSpeakers(false))
			m, _ = drive(m, tabKey)
			return m
		}},
		{name: "59x15", model: func(f *fakeVolume) tea.Model {
			return send(volumeScreen(f, mutedSpeakers(false)), resize(59, 15))
		}},
		{name: "unknown mute", model: func(f *fakeVolume) tea.Model {
			d := mutedSpeakers(false)
			d.Muted = nil
			return volumeScreen(f, d)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeVolume{}
			_, _ = drive(tt.model(f), key('m'))
			if len(f.calls) != 0 {
				t.Errorf("calls = %q, want none", f.calls)
			}
		})
	}
}

// actionsDevices returns an output and an input whose volume and mute states
// are known or not, as the flags say.
func actionsDevices(volumeKnown, muteKnown, muted bool) (audio.Device, audio.Device) {
	out, in := outputAt("Speakers", 50), inputAt("Mic", 40)
	for _, d := range []*audio.Device{&out, &in} {
		if !volumeKnown {
			d.Volume = nil
		}
		if muteKnown {
			d.Muted = boolPtr(muted)
		} else {
			d.Muted = nil
		}
	}
	return out, in
}

// TestActionsLine checks which keys the actions row names for each mix of
// known and unknown volume and mute, in both tabs.
func TestActionsLine(t *testing.T) {
	tests := []struct {
		name        string
		volumeKnown bool
		muteKnown   bool
		muted       bool
		outputs     string
		inputs      string
	}{
		{name: "both known", volumeKnown: true, muteKnown: true, outputs: "h/l volume · m mute · d default", inputs: "h/l gain · m mute · d default"},
		{name: "both known, muted", volumeKnown: true, muteKnown: true, muted: true, outputs: "h/l volume · m mute · d default", inputs: "h/l gain · m mute · d default"},
		{name: "mute unknown", volumeKnown: true, outputs: "h/l volume · d default", inputs: "h/l gain · d default"},
		{name: "volume unknown", muteKnown: true, outputs: "m mute · d default", inputs: "m mute · d default"},
		{name: "both unknown", outputs: "d default", inputs: "d default"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, in := actionsDevices(tt.volumeKnown, tt.muteKnown, tt.muted)
			s := newScript(&fakeVolume{}, out, in)
			if got := actionsRow(s.m.View().Content); got != tt.outputs {
				t.Errorf("Outputs actions = %q, want %q", got, tt.outputs)
			}
			s.play("tab")
			if got := actionsRow(s.m.View().Content); got != tt.inputs {
				t.Errorf("Inputs actions = %q, want %q", got, tt.inputs)
			}
		})
	}
}

// TestMuteFailure checks the notice of a failed mute, named by the state the
// command asked for.
func TestMuteFailure(t *testing.T) {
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
				s := newScript(f, mutedSpeakers(false))
				s.play("m", "end")
				if !strings.Contains(screenLines(s.m.View().Content)[0], "Could not mute: "+tt.want) {
					t.Errorf("first row = %q, want the mute failure with %q", screenLines(s.m.View().Content)[0], tt.want)
				}
			})
		}
	})
	t.Run("unmute is named when the device was muted", func(t *testing.T) {
		f := &fakeVolume{err: errors.New("boom")}
		s := newScript(f, mutedSpeakers(true))
		s.play("m", "end")
		if line := screenLines(s.m.View().Content)[0]; !strings.Contains(line, "Could not unmute: boom") {
			t.Errorf("first row = %q, want Could not unmute", line)
		}
	})
	t.Run("a second press after a failed command sends nothing", func(t *testing.T) {
		f := &fakeVolume{err: errors.New("boom")}
		s := newScript(f, mutedSpeakers(false))
		s.play("m", "m", "end")
		if want := []string{"Speakers mute"}; !reflect.DeepEqual(f.calls, want) {
			t.Errorf("calls = %q, want %q", f.calls, want)
		}
	})
	t.Run("a mute failure replaces a volume failure, and a key clears it", func(t *testing.T) {
		f := &fakeVolume{err: errors.New("boom")}
		s := newScript(f, mutedSpeakers(false))
		s.play("l", "m", "end", "end")
		if line := screenLines(s.m.View().Content)[0]; !strings.Contains(line, "Could not mute: boom") || strings.Contains(line, "volume") {
			t.Errorf("first row = %q, want only the mute failure", line)
		}
		s.play("j")
		if strings.Contains(s.m.View().Content, "Could not") {
			t.Error("the notice stayed after a key")
		}
	})
}
