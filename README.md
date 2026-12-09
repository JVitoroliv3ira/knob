# Knob

Knob is a read-only terminal listing of audio devices for Linux sessions using PipeWire through `pipewire-pulse`. It requires `pactl` with JSON output support.

Run with `go run ./cmd/knob`. Use `j`/`k` to navigate, `Tab` to switch between outputs and inputs, and `q` to quit. `internal/audio` reads configured volume/gain, mute state, and default devices into its startup snapshot, which the TUI displays for each device. Knob does not change audio settings or refresh these values while running.
