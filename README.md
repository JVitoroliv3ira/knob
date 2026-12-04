# knob

A lightweight terminal interface for managing system audio devices. The initial bootstrap provides the interactive TUI; no audio device or audio service is required.

## Requirements

- Go 1.25.0 or newer

## Development

Build the executable:

```sh
go build -o ./knob ./cmd/knob
```

Run the built executable:

```sh
./knob
```

Or run directly with Go:

```sh
go run ./cmd/knob
```

Run the test suite:

```sh
go test ./...
```

Press `q` or `Ctrl+C` to quit the TUI.
