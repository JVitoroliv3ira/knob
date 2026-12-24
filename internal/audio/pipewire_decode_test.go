package audio

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

const okValues = `"volume":1.0,"mute":false,"channelVolumes":[1.0,1.0]`

func ptrInt(v int) *int    { return &v }
func ptrBool(v bool) *bool { return &v }

// decodeDump reads one response and returns its endpoints, as the scenarios
// of this file expect.
func decodeDump(data []byte) ([]endpoint, error) {
	objects, err := decodeBatch(data)
	if err != nil {
		return nil, err
	}
	return decodeObjects(objects)
}

func dumpJSON(objects ...string) []byte {
	return []byte("[" + strings.Join(objects, ",") + "]")
}

// nodeJSON builds a PipeWire node. props holds extra props members written
// with a leading comma, and values holds the members of the first Props entry.
func nodeJSON(id int, class, name, description, props, values string) string {
	return fmt.Sprintf(`{"id":%d,"type":%q,"info":{"props":{"media.class":%q,"node.name":%q,"node.description":%q%s},"params":{"Props":[{%s}]}}}`,
		id, nodeType, class, name, description, props, values)
}

func deviceJSON(id int, description, routes string) string {
	return fmt.Sprintf(`{"id":%d,"type":%q,"info":{"props":{"device.description":%q},"params":{"Route":[%s]}}}`,
		id, deviceType, description, routes)
}

func routeJSON(direction, description string, device int) string {
	return fmt.Sprintf(`{"direction":%q,"description":%q,"device":%d}`, direction, description, device)
}

func metadataJSON(entries ...string) string {
	return fmt.Sprintf(`{"id":42,"type":%q,"props":{"metadata.name":"default"},"metadata":[%s]}`,
		metadataType, strings.Join(entries, ","))
}

func defaultJSON(key, name string) string {
	return fmt.Sprintf(`{"subject":0,"key":%q,"type":"Spa:String:JSON","value":{"name":%q}}`, key, name)
}

func TestDecodeDumpRealResponse(t *testing.T) {
	data, err := os.ReadFile("testdata/pw-dump.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	endpoints, err := decodeDump(data)
	if err != nil {
		t.Fatalf("decodeDump() error = %v", err)
	}

	got := finishDevices(endpoints, language.Tag{})
	want := []Device{
		{ID: "output:alsa_output.pci-0000_00_1f.3.analog-stereo", Name: "Áudio interno", Direction: Output, Volume: ptrInt(100), Default: ptrBool(false), Muted: ptrBool(false)},
		{ID: "output:alsa_output.pci-0000_01_00.1.hdmi-stereo", Name: "HDA NVidia", Direction: Output, Volume: ptrInt(40), Default: ptrBool(false), Muted: ptrBool(false)},
		{ID: "output:bluez_output.00_11_22_33_44_55.1", Name: "soundcore Space Q45", Direction: Output, Volume: ptrInt(87), Default: ptrBool(true), Muted: ptrBool(false)},
		{ID: "input:alsa_input.pci-0000_00_1f.3.analog-stereo", Name: "Áudio interno", Direction: Input, Volume: ptrInt(100), Default: ptrBool(false), Muted: ptrBool(false)},
		{ID: "input:alsa_input.usb-HP__Inc_HyperX_SoloCast-00.analog-stereo", Name: "HyperX SoloCast", Direction: Input, Volume: ptrInt(59), Default: ptrBool(true), Muted: ptrBool(false)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("devices = %+v\nwant %+v", got, want)
	}
}

func TestDecodeDumpName(t *testing.T) {
	const withDevice = `,"device.id":52`
	const nodeDescription = "Áudio interno Estéreo analógico"
	tests := []struct {
		name    string
		objects []string
		want    string
	}{
		{
			name: "device description with accents",
			objects: []string{
				deviceJSON(52, "Áudio interno", ""),
				nodeJSON(61, "Audio/Sink", "out.a", nodeDescription, withDevice, okValues),
			},
			want: "Áudio interno",
		},
		{
			name: "device description missing",
			objects: []string{
				deviceJSON(52, "", ""),
				nodeJSON(61, "Audio/Sink", "out.a", nodeDescription, withDevice, okValues),
			},
			want: nodeDescription,
		},
		{
			name: "device description is (null)",
			objects: []string{
				deviceJSON(52, "(null)", ""),
				nodeJSON(61, "Audio/Sink", "out.a", nodeDescription, withDevice, okValues),
			},
			want: nodeDescription,
		},
		{
			name: "device object missing",
			objects: []string{
				nodeJSON(61, "Audio/Sink", "out.a", nodeDescription, withDevice, okValues),
			},
			want: nodeDescription,
		},
		{
			name: "no device and no node description",
			objects: []string{
				nodeJSON(61, "Audio/Sink", "out.a", "", "", okValues),
			},
			want: "out.a",
		},
		{
			name: "node description is (null)",
			objects: []string{
				nodeJSON(61, "Audio/Sink", "out.a", "(null)", "", okValues),
			},
			want: "out.a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoints, err := decodeDump(dumpJSON(tt.objects...))
			if err != nil {
				t.Fatalf("decodeDump() error = %v", err)
			}
			if got := endpoints[0].device.Name; got != tt.want {
				t.Fatalf("Name = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecodeDumpVolume(t *testing.T) {
	tests := []struct {
		name   string
		values string
		want   *int
	}{
		{name: "system scale", values: `"mute":false,"channelVolumes":[0.063997,0.063997]`, want: ptrInt(40)},
		{name: "above 100 percent", values: `"mute":false,"channelVolumes":[1.273437]`, want: ptrInt(108)},
		{name: "different channels use the highest", values: `"mute":false,"channelVolumes":[0.063997,1.0]`, want: ptrInt(100)},
		{name: "zero", values: `"mute":false,"channelVolumes":[0,0]`, want: ptrInt(0)},
		{name: "muted keeps the volume", values: `"mute":true,"channelVolumes":[0.203532]`, want: ptrInt(59)},
		{name: "missing", values: `"mute":false`, want: nil},
		{name: "null", values: `"mute":false,"channelVolumes":null`, want: nil},
		{name: "empty", values: `"mute":false,"channelVolumes":[]`, want: nil},
		{name: "negative", values: `"mute":false,"channelVolumes":[-1]`, want: nil},
		{name: "text", values: `"mute":false,"channelVolumes":"x"`, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := nodeJSON(61, "Audio/Sink", "out.a", "Saída A", "", tt.values)
			endpoints, err := decodeDump(dumpJSON(node))
			if err != nil {
				t.Fatalf("decodeDump() error = %v", err)
			}
			if got := endpoints[0].device.Volume; !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Volume = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDecodeDumpMuted(t *testing.T) {
	tests := []struct {
		name   string
		values string
		want   *bool
	}{
		{name: "muted", values: `"mute":true,"channelVolumes":[1.0]`, want: ptrBool(true)},
		{name: "unmuted", values: `"mute":false,"channelVolumes":[1.0]`, want: ptrBool(false)},
		{name: "missing", values: `"channelVolumes":[1.0]`, want: nil},
		{name: "text", values: `"mute":"no","channelVolumes":[1.0]`, want: nil},
		{name: "null", values: `"mute":null,"channelVolumes":[1.0]`, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := nodeJSON(61, "Audio/Sink", "out.a", "Saída A", "", tt.values)
			endpoints, err := decodeDump(dumpJSON(node))
			if err != nil {
				t.Fatalf("decodeDump() error = %v", err)
			}
			if got := endpoints[0].device.Muted; !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Muted = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDecodeDumpDefault(t *testing.T) {
	const sinkKey, sourceKey = "default.audio.sink", "default.audio.source"
	tests := []struct {
		name       string
		metadata   string
		wantOutput *bool
		wantInput  *bool
	}{
		{
			name:       "both defaults listed",
			metadata:   metadataJSON(defaultJSON(sinkKey, "out.a"), defaultJSON(sourceKey, "in.b")),
			wantOutput: ptrBool(true),
			wantInput:  ptrBool(true),
		},
		{
			name:       "default outside the list",
			metadata:   metadataJSON(defaultJSON(sinkKey, "out.other"), defaultJSON(sourceKey, "in.b")),
			wantOutput: ptrBool(false),
			wantInput:  ptrBool(true),
		},
		{
			name:       "source default names an output",
			metadata:   metadataJSON(defaultJSON(sinkKey, "out.a"), defaultJSON(sourceKey, "out.a")),
			wantOutput: ptrBool(true),
			wantInput:  ptrBool(false),
		},
		{
			name:       "sink key missing",
			metadata:   metadataJSON(defaultJSON(sourceKey, "in.b")),
			wantOutput: ptrBool(false),
			wantInput:  ptrBool(true),
		},
		{
			name: "unreadable sink value",
			metadata: metadataJSON(
				`{"subject":0,"key":"default.audio.sink","type":"Spa:String:JSON","value":"oops"}`,
				defaultJSON(sourceKey, "in.b"),
			),
			wantOutput: nil,
			wantInput:  ptrBool(true),
		},
		{
			name:       "no default metadata",
			metadata:   "",
			wantOutput: nil,
			wantInput:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			objects := []string{
				nodeJSON(61, "Audio/Sink", "out.a", "Saída A", "", okValues),
				nodeJSON(62, "Audio/Source", "in.b", "Entrada B", "", okValues),
			}
			if tt.metadata != "" {
				objects = append(objects, tt.metadata)
			}
			endpoints, err := decodeDump(dumpJSON(objects...))
			if err != nil {
				t.Fatalf("decodeDump() error = %v", err)
			}
			if got := endpoints[0].device.Default; !reflect.DeepEqual(got, tt.wantOutput) {
				t.Fatalf("output Default = %v, want %v", got, tt.wantOutput)
			}
			if got := endpoints[1].device.Default; !reflect.DeepEqual(got, tt.wantInput) {
				t.Fatalf("input Default = %v, want %v", got, tt.wantInput)
			}
		})
	}
}

func TestDecodeDumpPort(t *testing.T) {
	const linked = `,"device.id":52,"card.profile.device":7`
	tests := []struct {
		name    string
		objects []string
		want    string
	}{
		{
			name: "route with the same direction and profile device",
			objects: []string{
				deviceJSON(52, "Áudio interno", routeJSON("Output", "Alto-falantes", 7)),
				nodeJSON(61, "Audio/Sink", "out.a", "Saída A", linked, okValues),
			},
			want: "Alto-falantes",
		},
		{
			name: "route of another direction",
			objects: []string{
				deviceJSON(52, "Áudio interno", routeJSON("Input", "Microfone", 7)),
				nodeJSON(61, "Audio/Sink", "out.a", "Saída A", linked, okValues),
			},
			want: "",
		},
		{
			name: "route of another profile device",
			objects: []string{
				deviceJSON(52, "Áudio interno", routeJSON("Output", "HDMI", 4)),
				nodeJSON(61, "Audio/Sink", "out.a", "Saída A", linked, okValues),
			},
			want: "",
		},
		{
			name: "node without profile device",
			objects: []string{
				deviceJSON(52, "Áudio interno", routeJSON("Output", "Alto-falantes", 7)),
				nodeJSON(61, "Audio/Sink", "out.a", "Saída A", `,"device.id":52`, okValues),
			},
			want: "",
		},
		{
			name: "device object missing",
			objects: []string{
				nodeJSON(61, "Audio/Sink", "out.a", "Saída A", linked, okValues),
			},
			want: "",
		},
		{
			name: "route description is (null)",
			objects: []string{
				deviceJSON(52, "Áudio interno", routeJSON("Output", "(null)", 7)),
				nodeJSON(61, "Audio/Sink", "out.a", "Saída A", linked, okValues),
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoints, err := decodeDump(dumpJSON(tt.objects...))
			if err != nil {
				t.Fatalf("decodeDump() error = %v", err)
			}
			if got := endpoints[0].port; got != tt.want {
				t.Fatalf("port = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecodeDumpClasses(t *testing.T) {
	tests := []struct {
		name    string
		class   string
		wantIDs []string
	}{
		{name: "sink is an output", class: "Audio/Sink", wantIDs: []string{"output:x"}},
		{name: "source is an input", class: "Audio/Source", wantIDs: []string{"input:x"}},
		{name: "virtual source is an input", class: "Audio/Source/Virtual", wantIDs: []string{"input:x"}},
		{name: "duplex gives one output and one input", class: "Audio/Duplex", wantIDs: []string{"output:x", "input:x"}},
		{name: "application stream is ignored", class: "Stream/Output/Audio", wantIDs: []string{}},
		{name: "device class is ignored", class: "Audio/Device", wantIDs: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoints, err := decodeDump(dumpJSON(nodeJSON(1, tt.class, "x", "X", "", okValues)))
			if err != nil {
				t.Fatalf("decodeDump() error = %v", err)
			}
			ids := []string{}
			for _, e := range endpoints {
				ids = append(ids, e.device.ID)
			}
			if !reflect.DeepEqual(ids, tt.wantIDs) {
				t.Fatalf("IDs = %v, want %v", ids, tt.wantIDs)
			}
		})
	}
}

func TestDecodeDumpIgnoresUnrelated(t *testing.T) {
	sink := nodeJSON(61, "Audio/Sink", "out.a", "Saída A", "", okValues)
	tests := []struct {
		name      string
		input     string
		wantCount int
	}{
		{name: "empty list", input: "[]", wantCount: 0},
		{
			name:      "module with an unexpected info format",
			input:     "[" + `{"id":5,"type":"PipeWire:Interface:Module","info":"weird"},` + sink + "]",
			wantCount: 1,
		},
		{
			name:      "client without props",
			input:     "[" + `{"id":6,"type":"PipeWire:Interface:Client"},` + sink + "]",
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoints, err := decodeDump([]byte(tt.input))
			if err != nil {
				t.Fatalf("decodeDump() error = %v", err)
			}
			if len(endpoints) != tt.wantCount {
				t.Fatalf("got %d endpoints, want %d", len(endpoints), tt.wantCount)
			}
		})
	}
}

func TestDecodeDumpInvalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty input", input: ""},
		{name: "null", input: "null"},
		{name: "object instead of list", input: `{}`},
		{name: "truncated JSON", input: `[{"id":61,"type"`},
		{
			name:  "audio node without name",
			input: string(dumpJSON(nodeJSON(61, "Audio/Sink", "", "Saída A", "", okValues))),
		},
		{
			name: "same name twice in one direction",
			input: string(dumpJSON(
				nodeJSON(61, "Audio/Sink", "out.a", "Saída A", "", okValues),
				nodeJSON(62, "Audio/Sink", "out.a", "Saída B", "", okValues),
			)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoints, err := decodeDump([]byte(tt.input))
			if !errors.Is(err, ErrInvalidResponse) {
				t.Fatalf("error = %v, want ErrInvalidResponse", err)
			}
			if endpoints != nil {
				t.Fatalf("endpoints = %+v, want nil", endpoints)
			}
		})
	}
}

// TestDecodeDumpSkipsBluetoothLoopback checks that the loopback stream a
// Bluetooth device creates is not a device, while a source of the same class
// without the mark is.
func TestDecodeDumpSkipsBluetoothLoopback(t *testing.T) {
	tests := []struct {
		name  string
		props string
		want  int
	}{
		{name: "loopback stream is skipped", props: `,"bluez5.loopback":true`, want: 0},
		{name: "source without the mark is kept", props: ``, want: 1},
		{name: "mark set to false is kept", props: `,"bluez5.loopback":false`, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := dumpJSON(nodeJSON(1, "Audio/Source", "bluez_input.x", "soundcore Space Q45", tt.props, okValues))
			endpoints, err := decodeDump(data)
			if err != nil {
				t.Fatalf("decodeDump() error = %v", err)
			}
			if len(endpoints) != tt.want {
				t.Errorf("got %d endpoints, want %d", len(endpoints), tt.want)
			}
		})
	}
}
