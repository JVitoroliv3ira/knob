package audio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

		id := fmt.Sprintf("pactl:%s:%s", direction, backendName)
		if _, exists := seenIDs[id]; exists {
			return nil, invalidResponse("duplicate device ID %q", id)
		}
		seenIDs[id] = struct{}{}
		devices = append(devices, Device{ID: id, Name: description, Direction: direction})
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return devices, nil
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
