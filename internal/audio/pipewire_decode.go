package audio

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// Object types of a pw-dump response that Knob reads. Other types are skipped.
const (
	nodeType     = "PipeWire:Interface:Node"
	deviceType   = "PipeWire:Interface:Device"
	metadataType = "PipeWire:Interface:Metadata"
)

// Keys of the default metadata that name the default output and input.
const (
	defaultSinkKey   = "default.audio.sink"
	defaultSourceKey = "default.audio.source"
)

// pwObject is one object of a pw-dump response. Info and Props stay raw
// because only some object types carry them.
type pwObject struct {
	ID       int             `json:"id"`
	Type     string          `json:"type"`
	Info     json.RawMessage `json:"info"`
	Props    json.RawMessage `json:"props"`
	Metadata json.RawMessage `json:"metadata"`
}

type pwNodeInfo struct {
	Props struct {
		MediaClass    string `json:"media.class"`
		Name          string `json:"node.name"`
		Description   string `json:"node.description"`
		DeviceID      *int   `json:"device.id"`
		ProfileDevice *int   `json:"card.profile.device"`
		// BluezLoopback marks the stream that Bluetooth creates between a
		// headset and the system. It is a route, not a device.
		BluezLoopback bool `json:"bluez5.loopback"`
	} `json:"props"`
	Params struct {
		// Each member is kept raw, so an unreadable value becomes unknown
		// instead of invalidating the whole response.
		Props []map[string]json.RawMessage `json:"Props"`
	} `json:"params"`
}

type pwDeviceInfo struct {
	Props struct {
		Description string `json:"device.description"`
	} `json:"props"`
	Params struct {
		Route []pwRoute `json:"Route"`
	} `json:"params"`
}

type pwRoute struct {
	Direction   string `json:"direction"`
	Description string `json:"description"`
	Device      *int   `json:"device"`
}

// audioNode is a node of an audio class, with the directions it provides.
type audioNode struct {
	info       pwNodeInfo
	directions []Direction
}

// defaultSetting is the device name the default metadata reports for one key.
// When readable is false the value could not be read, so it is unknown.
type defaultSetting struct {
	name     string
	readable bool
}

// dumpState collects the objects of one response. Nodes can refer to devices
// and defaults that come later in the list, so they are resolved at the end.
type dumpState struct {
	devices     map[int]pwDeviceInfo
	defaults    map[string]defaultSetting
	hasDefaults bool
	nodes       []audioNode
}

// decodeBatch reads one response of pw-dump, which must be a JSON array of
// objects.
func decodeBatch(data []byte) ([]pwObject, error) {
	var objects []pwObject
	if err := json.Unmarshal(data, &objects); err != nil || objects == nil {
		return nil, invalidResponse("expected a JSON array")
	}
	return objects, nil
}

// decodeObjects converts objects into endpoints. Only audio nodes are kept;
// any other object is skipped without being read. Nodes can refer to devices
// and defaults that come later in the list, so the order does not matter.
func decodeObjects(objects []pwObject) ([]endpoint, error) {
	state := dumpState{
		devices:  make(map[int]pwDeviceInfo),
		defaults: make(map[string]defaultSetting),
	}
	for _, object := range objects {
		if err := state.add(object); err != nil {
			return nil, err
		}
	}
	return state.endpoints()
}

func (s *dumpState) add(object pwObject) error {
	switch object.Type {
	case nodeType:
		return s.addNode(object.Info)
	case deviceType:
		return s.addDevice(object.ID, object.Info)
	case metadataType:
		return s.addMetadata(object.Props, object.Metadata)
	}
	return nil
}

func (s *dumpState) addNode(info json.RawMessage) error {
	var parsed pwNodeInfo
	if err := json.Unmarshal(info, &parsed); err != nil {
		return invalidResponse("node info: %v", err)
	}
	directions := directionsOf(parsed.Props.MediaClass)
	if directions == nil || parsed.Props.BluezLoopback {
		return nil
	}
	if parsed.Props.Name == "" {
		return invalidResponse("audio node without node.name")
	}
	s.nodes = append(s.nodes, audioNode{info: parsed, directions: directions})
	return nil
}

func (s *dumpState) addDevice(id int, info json.RawMessage) error {
	var parsed pwDeviceInfo
	if err := json.Unmarshal(info, &parsed); err != nil {
		return invalidResponse("device %d info: %v", id, err)
	}
	s.devices[id] = parsed
	return nil
}

// addMetadata reads the first default metadata object only. Other metadata
// objects are not used.
func (s *dumpState) addMetadata(props, entries json.RawMessage) error {
	var header struct {
		Name string `json:"metadata.name"`
	}
	if err := json.Unmarshal(props, &header); err != nil {
		return invalidResponse("metadata props: %v", err)
	}
	if header.Name != "default" || s.hasDefaults {
		return nil
	}

	var list []struct {
		Key   string          `json:"key"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(entries, &list); err != nil {
		return invalidResponse("default metadata: %v", err)
	}
	for _, entry := range list {
		s.defaults[entry.Key] = parseDefault(entry.Value)
	}
	s.hasDefaults = true
	return nil
}

func parseDefault(value json.RawMessage) defaultSetting {
	var parsed struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(value, &parsed) != nil || parsed.Name == "" {
		return defaultSetting{}
	}
	return defaultSetting{name: parsed.Name, readable: true}
}

func (s dumpState) endpoints() ([]endpoint, error) {
	seen := make(map[string]struct{}, len(s.nodes))
	endpoints := make([]endpoint, 0, len(s.nodes))
	for _, node := range s.nodes {
		for _, direction := range node.directions {
			id := string(direction) + ":" + node.info.Props.Name
			if _, dup := seen[id]; dup {
				return nil, invalidResponse("duplicate device ID %q", id)
			}
			seen[id] = struct{}{}
			endpoints = append(endpoints, endpoint{
				device: s.device(node.info, direction, id),
				port:   s.port(node.info, direction),
			})
		}
	}
	return endpoints, nil
}

func (s dumpState) device(info pwNodeInfo, direction Direction, id string) Device {
	return Device{
		ID:        id,
		Name:      s.displayName(info),
		Direction: direction,
		Volume:    info.volume(),
		Default:   s.isDefault(info.Props.Name, direction),
		Muted:     info.muted(),
	}
}

// displayName prefers the device's own description, which names the hardware
// without the profile, and falls back to the node's description and then its
// technical name.
func (s dumpState) displayName(info pwNodeInfo) string {
	if device, ok := s.linkedDevice(info); ok && usable(device.Props.Description) {
		return device.Props.Description
	}
	if usable(info.Props.Description) {
		return info.Props.Description
	}
	return info.Props.Name
}

// port returns the description of the route in use for this node, or an empty
// string when it is unknown.
func (s dumpState) port(info pwNodeInfo, direction Direction) string {
	device, ok := s.linkedDevice(info)
	if !ok || info.Props.ProfileDevice == nil {
		return ""
	}
	for _, route := range device.Params.Route {
		matches := route.Direction == routeDirection(direction) &&
			route.Device != nil && *route.Device == *info.Props.ProfileDevice
		if matches && usable(route.Description) {
			return route.Description
		}
	}
	return ""
}

func (s dumpState) linkedDevice(info pwNodeInfo) (pwDeviceInfo, bool) {
	if info.Props.DeviceID == nil {
		return pwDeviceInfo{}, false
	}
	device, ok := s.devices[*info.Props.DeviceID]
	return device, ok
}

// isDefault returns nil when the default is unknown: there is no default
// metadata or its value cannot be read. A missing key means there is no
// default for that direction, which is false, not unknown.
func (s dumpState) isDefault(name string, direction Direction) *bool {
	if !s.hasDefaults {
		return nil
	}
	setting, listed := s.defaults[defaultKey(direction)]
	if !listed {
		return ptrFalse()
	}
	if !setting.readable {
		return nil
	}
	isDefault := setting.name == name
	return &isDefault
}

func (n pwNodeInfo) firstProps() map[string]json.RawMessage {
	if len(n.Params.Props) == 0 {
		return nil
	}
	return n.Params.Props[0]
}

// volume returns the highest channel in percent of the system scale. The
// PipeWire value is linear, and its cube root matches the scale the system
// shows.
func (n pwNodeInfo) volume() *int {
	var channels []float64
	if json.Unmarshal(n.firstProps()["channelVolumes"], &channels) != nil || len(channels) == 0 {
		return nil
	}
	peak := 0.0
	for _, channel := range channels {
		if channel < 0 {
			return nil
		}
		peak = max(peak, channel)
	}
	percent := int(math.Round(math.Cbrt(peak) * 100))
	return &percent
}

func (n pwNodeInfo) muted() *bool {
	var muted *bool
	if json.Unmarshal(n.firstProps()["mute"], &muted) != nil || muted == nil {
		return nil
	}
	return muted
}

func directionsOf(mediaClass string) []Direction {
	switch mediaClass {
	case "Audio/Sink":
		return []Direction{Output}
	case "Audio/Source", "Audio/Source/Virtual":
		return []Direction{Input}
	case "Audio/Duplex":
		return []Direction{Output, Input}
	}
	return nil
}

func defaultKey(direction Direction) string {
	if direction == Output {
		return defaultSinkKey
	}
	return defaultSourceKey
}

func routeDirection(direction Direction) string {
	if direction == Output {
		return "Output"
	}
	return "Input"
}

// usable reports whether a text from the system can be shown as a name.
func usable(text string) bool {
	trimmed := strings.TrimSpace(text)
	return trimmed != "" && trimmed != "(null)"
}

func ptrFalse() *bool {
	value := false
	return &value
}

func invalidResponse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidResponse, fmt.Sprintf(format, args...))
}
