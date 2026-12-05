package audio

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var pipeWireServerName = regexp.MustCompile(`^PulseAudio \(on PipeWire (.+)\)$`)

func decodePactlBackend(data []byte) (string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		return "", invalidResponse("expected an info object")
	}
	name, err := requiredString(fields, "server_name")
	if err != nil || strings.TrimSpace(name) == "" {
		return "", invalidResponse("server_name must be a nonblank string")
	}
	match := pipeWireServerName.FindStringSubmatch(name)
	if len(match) != 2 || strings.TrimSpace(match[1]) == "" {
		return "", fmt.Errorf("%w: %s", ErrUnsupportedBackend, name)
	}
	return "PipeWire", nil
}
