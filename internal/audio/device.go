package audio

// Direction identifies whether an audio device is an input or an output.
type Direction string

const (
	Input  Direction = "input"
	Output Direction = "output"
)

// Device is a normalized audio endpoint exposed by a backend.
type Device struct {
	ID           string
	Name         string
	Direction    Direction
	LevelPercent *float64
	Muted        *bool
}
