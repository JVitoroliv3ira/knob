# Knob

Knob is a read-only terminal listing of audio devices for Linux sessions using PipeWire through `pipewire-pulse`. It requires `pactl` with JSON output support.

Run with `go run ./cmd/knob`. Use `j`/`k` to navigate, `Tab` to switch between outputs and inputs, and `q` to quit. The `50% (example)` volume and `Unmuted (example)` mute labels are fixed illustrative examples; Knob does not read or change device state.
