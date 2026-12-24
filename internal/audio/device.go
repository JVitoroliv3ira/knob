package audio

import "errors"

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

// Errors returned by ListDevices. Callers distinguish them with errors.Is.
var (
	ErrToolNotFound       = errors.New("audio tool not found")
	ErrServiceUnavailable = errors.New("audio service unavailable")
	ErrTimeout            = errors.New("audio query timed out")
	ErrInvalidResponse    = errors.New("invalid audio response")
)
