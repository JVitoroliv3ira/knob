# Task 002-1 — Audio device model and `pactl` response normalization

- **Plan:** [Audio Device Discovery Implementation Plan](../plans/plan-002-audio-device-discovery.md)
- **Spec:** [SPEC-002 — Audio device discovery](../specs/spec-002-audio-device-discovery.md)
- **Prerequisite:** SPEC-001 bootstrap.

## Deliverable

Decode `pactl` JSON lists into normalized devices without launching a command. Follow the parent plan's global constraints.

**Files to create:** `internal/audio/device.go`, `internal/audio/pactl_response.go`, `internal/audio/pactl_response_test.go`.

**Interfaces:** `type Direction string`, `Input Direction = "input"`, `Output Direction = "output"`, `type Device struct { ID string; Name string; Direction Direction }`, `var ErrInvalidResponse error`, and `func decodePactlList(ctx context.Context, data []byte, direction Direction) ([]Device, error)`.

## Steps

1. [ ] Base fixtures on the consumed fields from a supported session's `pactl` JSON. Cross-check source `monitor_source` metadata with `Monitor of Sink` in the text listing. Keep automated tests independent of the session.
2. [ ] Write `TestDecodePactlListDevices`: a sink and source both named `shared` with description `Studio` have the expected directions and distinct nonempty IDs. Other endpoints sharing the description have distinct IDs; reordering records preserves IDs. In `TestDecodePactlListMonitors`, exclude an ordinary-named monitor and retain `virtual.monitor` and another non-monitor virtual input. Add `TestDecodePactlListEmpty` for `[]` and `TestDecodePactlListDisplayName` for fallback when a description is absent, null, or blank.
3. [ ] Write `TestDecodePactlListInvalid`: malformed JSON, `null`, a top-level object, non-object entries, missing or blank names, wrong consumed field types, duplicate retained names, a valid record followed by a malformed one, and trailing JSON all return nil devices and match `ErrInvalidResponse` via `errors.Is`. `TestDecodePactlListCanceled` checks nil devices and `context.Canceled`.
4. [ ] Run `go test ./internal/audio -run '^TestDecodePactlList'`. Confirm Red: the decoder and device types are undefined.
5. [ ] Decode exactly one JSON array of objects, ignoring unrelated fields. Check context during iteration. Use the `monitor_source` sink relationship, not endpoint names or the contents of the sinks list. Use opaque IDs of the form `pactl:<direction>:<backend name>` and reject duplicate retained IDs.
6. [ ] Format and rerun the focused command and `go test ./...`. Confirm Green and refactor if needed. Commit only if authorized.
