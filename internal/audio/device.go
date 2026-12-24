package audio

import (
	"errors"
	"fmt"
	"strings"
)

// Direction identifies whether an audio device is an input or an output.
type Direction string

const (
	Input  Direction = "input"
	Output Direction = "output"
)

// Device is an audio endpoint as the rest of the application sees it. Nil
// pointers mean the value could not be read from the system, never zero or
// false.
type Device struct {
	ID        string
	Name      string
	Direction Direction
	Volume    *int
	Default   *bool
	Muted     *bool
}

// Errors returned by Watch and the changes. Callers distinguish them with
// errors.Is.
var (
	ErrToolNotFound       = errors.New("audio tool not found")
	ErrServiceUnavailable = errors.New("audio service unavailable")
	ErrRefused            = errors.New("audio service refused")
	ErrTimeout            = errors.New("audio request timed out")
	ErrInvalidResponse    = errors.New("invalid audio response")
)

// deviceID builds the ID of a device from its direction and technical name.
// The direction comes first, so the name may contain colons.
func deviceID(direction Direction, name string) string {
	return string(direction) + ":" + name
}

// parseDeviceID splits an ID made by deviceID. Only the first colon separates
// the direction, because technical names may contain colons too.
func parseDeviceID(id string) (Direction, string, error) {
	text, name, found := strings.Cut(id, ":")
	direction := Direction(text)
	if !found || name == "" || (direction != Input && direction != Output) {
		return "", "", fmt.Errorf("invalid device ID %q", id)
	}
	return direction, name, nil
}
