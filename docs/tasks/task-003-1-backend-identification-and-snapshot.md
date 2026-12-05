# Task 003-1 — Backend identification and snapshot

- **Plan:** [SPEC-003 implementation plan](../plans/plan-003-audio-device-listing.md)
- **Spec:** [SPEC-003](../specs/spec-003-audio-device-listing.md), FR-001, FR-002, NFR-003
- **Files:** Modify `internal/audio/discovery.go` and `internal/audio/discovery_test.go`; create `internal/audio/pactl_info.go`.

## Interfaces

- Consumes `pactlRunner`, `runPactl`, `decodePactlList`, the existing error sentinels, and `Device`.
- Produces `type Snapshot struct { BackendLabel string; Devices []Device }`, `func Discover(ctx context.Context) (Snapshot, error)`, and `ErrUnsupportedBackend`.
- Private interfaces: `func discover(ctx context.Context, goos string, timeout time.Duration, run pactlRunner) (Snapshot, error)` and `func decodePactlBackend(data []byte) (string, error)`.

## Steps

- [ ] Write `TestDiscoverBackendIdentification` with a fake runner. `{"server_name":"PulseAudio (on PipeWire 1.2.7)"}` yields `PipeWire`; `{"server_name":"pulseaudio"}` yields `ErrUnsupportedBackend`. Check invalid JSON, `null`, `{}`, and missing, empty, whitespace-only, or non-string `server_name` against `ErrInvalidResponse`. Identification errors yield an empty snapshot and do not run either list.
- [ ] Update `TestDiscoverFreshListing`, `TestDiscoverEmptyDirections`, `TestDiscoverFailures`, `TestDiscoverCancellation`, and `TestDiscoverDeadline`. Assert exact command order and no retries, `PipeWire` on successful empty lists, and no devices on any failure. After successful identification, preserve the label even if listing sources fails after valid sinks. Cover cancellation during `info` and during sources; assert all commands share one deadline no later than the caller’s deadline.
- [ ] Run `go test ./internal/audio -run '^TestDiscover' -count=1`. Expect Red because the snapshot and identification contract do not yet exist.
- [ ] Run `pactl --format=json info` via the existing runner before lists. Parse only `server_name`. Recognize `PulseAudio (on PipeWire <version>)` with a nonblank version; do not use substring matching. Return `ErrUnsupportedBackend` for other nonblank server names. Use the existing deadline and error classifications for the probe too. Once the label is confirmed, keep it in the snapshot on subsequent errors, but do not populate `Devices` unless both lists succeed. Preserve normalization and cancellation checks.
- [ ] Format and rerun the focused test and `go test ./...`. Expect both to pass. Refactor only while green.
