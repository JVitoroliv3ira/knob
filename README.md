# Knob

Knob is a read-only terminal listing of audio devices for Linux sessions using PipeWire through `pipewire-pulse`. It requires `pactl` with JSON output support.

Run with `go run ./cmd/knob`. Use `j`/`k` to navigate, `Tab` to switch between outputs and inputs, and `q` to quit. `internal/audio` reads configured volume/gain, mute state, and default devices into its discovery snapshot. The TUI's `50% (example)` volume and `Unmuted (example)` mute labels remain fixed illustrative examples. Knob is read-only and does not change device state.
