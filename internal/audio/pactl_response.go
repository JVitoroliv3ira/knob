package audio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalidResponse indicates that pactl returned data outside the expected JSON shape.
var ErrInvalidResponse = errors.New("invalid pactl response")

// decodePactlList normalizes one JSON list returned by pactl without invoking pactl itself.
func decodePactlList(ctx context.Context, data []byte, direction Direction) ([]Device, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if direction != Input && direction != Output {
		return nil, invalidResponse("unsupported direction %q", direction)
	}

	var entries []json.RawMessage
	if err := json.Unmarshal(data, &entries); err != nil || entries == nil {
		return nil, invalidResponse("expected a JSON array")
	}

	devices := make([]Device, 0, len(entries))
	seenIDs := make(map[string]struct{}, len(entries))
	for i, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var fields map[string]json.RawMessage
		if err := json.Unmarshal(entry, &fields); err != nil || fields == nil {
			return nil, invalidResponse("entry %d must be an object", i)
		}

		backendName, err := requiredString(fields, "name")
		if err != nil || strings.TrimSpace(backendName) == "" {
			return nil, invalidResponse("entry %d has an invalid name", i)
		}

		var description string
		if raw, ok := fields["description"]; ok && !bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			if err := json.Unmarshal(raw, &description); err != nil {
				return nil, invalidResponse("entry %d has an invalid description", i)
			}
		}
		if strings.TrimSpace(description) == "" || description == "(null)" {
			description = backendName
		}

		if direction == Input {
			monitorSource, err := optionalString(fields, "monitor_source")
			if err != nil {
				return nil, invalidResponse("entry %d has an invalid monitor_source", i)
			}
			if strings.TrimSpace(monitorSource) != "" {
				continue
			}
		}

		id := pactlDeviceID(direction, backendName)
		level := parseLevel(fields["volume"])
		muted := parseMute(fields["mute"])
		if _, exists := seenIDs[id]; exists {
			return nil, invalidResponse("duplicate device ID %q", id)
		}
		seenIDs[id] = struct{}{}
		devices = append(devices, Device{ID: id, Name: description, Direction: direction, LevelPercent: level, Muted: muted})
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return devices, nil
}

func parseLevel(raw json.RawMessage) *float64 {
	var channels map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &channels) != nil || len(channels) == 0 {
		return nil
	}
	total := 0.0
	for _, channel := range channels {
		var values map[string]json.RawMessage
		if json.Unmarshal(channel, &values) != nil {
			return nil
		}
		var text string
		if json.Unmarshal(values["value_percent"], &text) != nil {
			return nil
		}
		text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text), "%"))
		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil
		}
		total += value
	}
	average := total / float64(len(channels))
	return &average
}

func parseMute(raw json.RawMessage) *bool {
	var value bool
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || json.Unmarshal(trimmed, &value) != nil {
		return nil
	}
	return &value
}

func pactlDeviceID(direction Direction, backendName string) string {
	return fmt.Sprintf("pactl:%s:%s", direction, backendName)
}

func requiredString(fields map[string]json.RawMessage, name string) (string, error) {
	raw, ok := fields[name]
	if !ok {
		return "", fmt.Errorf("missing %s", name)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return value, nil
}

func optionalString(fields map[string]json.RawMessage, name string) (string, error) {
	raw, ok := fields[name]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return value, nil
}

func invalidResponse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidResponse, fmt.Sprintf(format, args...))
}
