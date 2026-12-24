package audio

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

// clientJSON builds an object of a type Knob does not read.
func clientJSON(id int) string {
	return fmt.Sprintf(`{"id":%d,"type":"PipeWire:Interface:Client","info":{"props":{"application.name":"x"}}}`, id)
}

// removalJSON builds the update that tells an object was removed.
func removalJSON(id int) string {
	return fmt.Sprintf(`{"id":%d,"info":null}`, id)
}

// batchOf reads a batch written as JSON objects.
func batchOf(t *testing.T, objects ...string) []pwObject {
	t.Helper()
	batch, err := decodeBatch(dumpJSON(objects...))
	if err != nil {
		t.Fatalf("decodeBatch() error = %v", err)
	}
	return batch
}

// TestObjectStateApply checks the merge of batches into the state, and the
// changed flag that tells whether the stored objects differ.
func TestObjectStateApply(t *testing.T) {
	sink := func(id int, name string) string {
		return nodeJSON(id, "Audio/Sink", name, name, "", okValues)
	}
	source := func(id int, name string) string {
		return nodeJSON(id, "Audio/Source", name, name, "", okValues)
	}
	tests := []struct {
		name    string
		steps   [][]string
		changed []bool
		wantIDs []string
		wantErr error
	}{
		{
			name:    "client added and removed leaves the list equal",
			steps:   [][]string{{clientJSON(7)}, {removalJSON(7)}},
			changed: []bool{false, false},
		},
		{
			name:    "removal of an output removes it",
			steps:   [][]string{{sink(1, "a")}, {removalJSON(1)}},
			changed: []bool{true, true},
		},
		{
			name:    "reused ID keeps only the new object",
			steps:   [][]string{{sink(1, "a")}, {removalJSON(1)}, {source(1, "b")}},
			changed: []bool{true, true, true},
			wantIDs: []string{"input:b"},
		},
		{
			name:    "ID that now belongs to a client removes the output without a removal update",
			steps:   [][]string{{sink(1, "a")}, {clientJSON(1)}},
			changed: []bool{true, true},
		},
		{
			name:    "all devices removed is an empty list, not an error",
			steps:   [][]string{{sink(1, "a"), source(2, "b")}, {removalJSON(1), removalJSON(2)}},
			changed: []bool{true, true},
		},
		{
			name:    "same object sent again is not a change",
			steps:   [][]string{{sink(1, "a")}, {sink(1, "a")}},
			changed: []bool{true, false},
			wantIDs: []string{"output:a"},
		},
		{
			name:    "two nodes with the same name are invalid",
			steps:   [][]string{{sink(1, "dup"), sink(2, "dup")}},
			changed: []bool{true},
			wantErr: ErrInvalidResponse,
		},
		{
			name:    "next batch removes the repeated node and the list is valid",
			steps:   [][]string{{sink(1, "dup"), sink(2, "dup")}, {removalJSON(2)}},
			changed: []bool{true, true},
			wantIDs: []string{"output:dup"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := objectState{}
			for i, step := range tt.steps {
				if got := state.apply(batchOf(t, step...)); got != tt.changed[i] {
					t.Fatalf("step %d: apply() changed = %t, want %t", i, got, tt.changed[i])
				}
			}
			endpoints, err := state.endpoints()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("endpoints() error = %v, want %v", err, tt.wantErr)
			}
			checkEndpointIDs(t, endpoints, tt.wantIDs)
		})
	}
}

// checkEndpointIDs compares the IDs of endpoints, in order.
func checkEndpointIDs(t *testing.T, endpoints []endpoint, want []string) {
	t.Helper()
	var got []string
	for _, e := range endpoints {
		got = append(got, e.device.ID)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("IDs = %v, want %v", got, want)
	}
}

// wantDevice is an expected device, with the values shown on screen. Volume
// is in percent.
type wantDevice struct {
	id, name   string
	volume     int
	def, muted bool
}

// TestObjectStateSequence applies the captured sequence in order. Every batch
// must leave a readable state, and the checkpoints compare the devices with the
// values of the capture: the initial state, a volume change, the default output
// moving to another device and moving back.
func TestObjectStateSequence(t *testing.T) {
	data, err := os.ReadFile("testdata/pw-monitor.json")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	var batches [][]pwObject
	if err := json.Unmarshal(data, &batches); err != nil {
		t.Fatalf("decode testdata: %v", err)
	}
	checkpoints := map[int][]wantDevice{
		0: {
			{id: "output:alsa_output.pci-0000_00_1f.3.analog-stereo", name: "Áudio interno", volume: 100},
			{id: "output:alsa_output.pci-0000_01_00.1.hdmi-stereo", name: "HDA NVidia", volume: 40},
			{id: "output:bluez_output.00_11_22_33_44_55.1", name: "soundcore Space Q45", volume: 100, def: true},
			{id: "input:alsa_input.pci-0000_00_1f.3.analog-stereo", name: "Áudio interno", volume: 100},
			{id: "input:alsa_input.usb-HP__Inc_HyperX_SoloCast-00.analog-stereo", name: "HyperX SoloCast", volume: 80, def: true},
		},
		127: {
			{id: "output:alsa_output.pci-0000_00_1f.3.analog-stereo", name: "Áudio interno", volume: 76},
			{id: "output:alsa_output.pci-0000_01_00.1.hdmi-stereo", name: "HDA NVidia", volume: 40},
			{id: "output:bluez_output.00_11_22_33_44_55.1", name: "soundcore Space Q45", volume: 100, def: true},
			{id: "input:alsa_input.pci-0000_00_1f.3.analog-stereo", name: "Áudio interno", volume: 100},
			{id: "input:alsa_input.usb-HP__Inc_HyperX_SoloCast-00.analog-stereo", name: "HyperX SoloCast", volume: 80, def: true},
		},
		128: {
			{id: "output:alsa_output.pci-0000_00_1f.3.analog-stereo", name: "Áudio interno", volume: 76, def: true},
			{id: "output:alsa_output.pci-0000_01_00.1.hdmi-stereo", name: "HDA NVidia", volume: 40},
			{id: "output:bluez_output.00_11_22_33_44_55.1", name: "soundcore Space Q45", volume: 100},
			{id: "input:alsa_input.pci-0000_00_1f.3.analog-stereo", name: "Áudio interno", volume: 100},
			{id: "input:alsa_input.usb-HP__Inc_HyperX_SoloCast-00.analog-stereo", name: "HyperX SoloCast", volume: 80, def: true},
		},
		134: {
			{id: "output:alsa_output.pci-0000_00_1f.3.analog-stereo", name: "Áudio interno", volume: 76},
			{id: "output:alsa_output.pci-0000_01_00.1.hdmi-stereo", name: "HDA NVidia", volume: 40},
			{id: "output:bluez_output.00_11_22_33_44_55.1", name: "soundcore Space Q45", volume: 100, def: true},
			{id: "input:alsa_input.pci-0000_00_1f.3.analog-stereo", name: "Áudio interno", volume: 100},
			{id: "input:alsa_input.usb-HP__Inc_HyperX_SoloCast-00.analog-stereo", name: "HyperX SoloCast", volume: 80, def: true},
		},
	}

	state := objectState{}
	for i, batch := range batches {
		state.apply(batch)
		endpoints, err := state.endpoints()
		if err != nil {
			t.Fatalf("batch %d: endpoints() error = %v", i, err)
		}
		if want, ok := checkpoints[i]; ok {
			checkWantDevices(t, finishDevices(endpoints, language.Tag{}), want)
		}
	}
}

// checkWantDevices compares devices in order with the expected values.
func checkWantDevices(t *testing.T, devices []Device, want []wantDevice) {
	t.Helper()
	if len(devices) != len(want) {
		t.Fatalf("got %d devices, want %d: %+v", len(devices), len(want), devices)
	}
	for i, w := range want {
		d := devices[i]
		if d.ID != w.id || d.Name != w.name {
			t.Errorf("device %d = %q %q, want %q %q", i, d.ID, d.Name, w.id, w.name)
		}
		if d.Volume == nil || *d.Volume != w.volume {
			t.Errorf("%s volume = %v, want %d", d.ID, d.Volume, w.volume)
		}
		if d.Default == nil || *d.Default != w.def {
			t.Errorf("%s default = %v, want %t", d.ID, d.Default, w.def)
		}
		if d.Muted == nil || *d.Muted != w.muted {
			t.Errorf("%s muted = %v, want %t", d.ID, d.Muted, w.muted)
		}
	}
}

// TestObjectStateMetadataMerge checks that a metadata update carrying only the
// default output keeps the default input, as PipeWire sends it in the capture.
func TestObjectStateMetadataMerge(t *testing.T) {
	state := objectState{}
	state.apply(batchOf(t,
		nodeJSON(1, "Audio/Sink", "a", "a", "", okValues),
		nodeJSON(2, "Audio/Source", "b", "b", "", okValues),
		nodeJSON(3, "Audio/Sink", "c", "c", "", okValues),
		metadataJSON(defaultJSON(defaultSinkKey, "a"), defaultJSON(defaultSourceKey, "b")),
	))
	state.apply(batchOf(t, metadataJSON(defaultJSON(defaultSinkKey, "c"))))

	endpoints, err := state.endpoints()
	if err != nil {
		t.Fatalf("endpoints() error = %v", err)
	}
	wantDefault := map[string]bool{"output:a": false, "output:c": true, "input:b": true}
	devices := finishDevices(endpoints, language.Tag{})
	if len(devices) != len(wantDefault) {
		t.Fatalf("got %d devices, want %d", len(devices), len(wantDefault))
	}
	for _, d := range devices {
		if d.Default == nil || *d.Default != wantDefault[d.ID] {
			t.Errorf("%s default = %v, want %t", d.ID, d.Default, wantDefault[d.ID])
		}
	}
}

// TestObjectStateMetadataRemoval checks that an entry with no value removes its
// key, and that the other keys stay.
func TestObjectStateMetadataRemoval(t *testing.T) {
	state := objectState{}
	state.apply(batchOf(t,
		nodeJSON(2, "Audio/Source", "b", "b", "", okValues),
		metadataJSON(defaultJSON(defaultSinkKey, "a"), defaultJSON(defaultSourceKey, "b")),
	))
	state.apply(batchOf(t, metadataJSON(`{"subject":0,"key":"default.audio.source","type":"Spa:String:JSON","value":null}`)))

	endpoints, err := state.endpoints()
	if err != nil {
		t.Fatalf("endpoints() error = %v", err)
	}
	devices := finishDevices(endpoints, language.Tag{})
	if len(devices) != 1 || devices[0].Default == nil || *devices[0].Default {
		t.Fatalf("devices = %+v, want the source without default", devices)
	}
}
