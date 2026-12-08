package audio

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var pipeWireServerName = regexp.MustCompile(`^PulseAudio \(on PipeWire (.+)\)$`)

type pactlInfo struct {
	backendLabel      string
	defaultSinkName   string
	defaultSourceName string
}

func decodePactlInfo(data []byte) (pactlInfo, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		return pactlInfo{}, invalidResponse("expected an info object")
	}
	name, err := requiredString(fields, "server_name")
	if err != nil || strings.TrimSpace(name) == "" {
		return pactlInfo{}, invalidResponse("server_name must be a nonblank string")
	}
	match := pipeWireServerName.FindStringSubmatch(name)
	if len(match) != 2 || strings.TrimSpace(match[1]) == "" {
		return pactlInfo{}, fmt.Errorf("%w: %s", ErrUnsupportedBackend, name)
	}
	return pactlInfo{backendLabel: "PipeWire", defaultSinkName: optionalDefault(fields, "default_sink_name"), defaultSourceName: optionalDefault(fields, "default_source_name")}, nil
}

func optionalDefault(fields map[string]json.RawMessage, key string) string {
	var value string
	if json.Unmarshal(fields[key], &value) != nil || strings.TrimSpace(value) == "" {
		return ""
	}
	return value
}

// decodePactlBackend is retained as a compatibility helper for existing callers/tests.
func decodePactlBackend(data []byte) (string, error) {
	info, err := decodePactlInfo(data)
	return info.backendLabel, err
}
