# Task 005-2 — Default devices and complete snapshot

- **Plan:** [SPEC-005 implementation plan](../plans/plan-005-audio-device-state.md)
- **Spec:** [SPEC-005](../specs/spec-005-audio-device-state.md), FR-003, FR-005, NFR-001–003, AC-003–006
- **Files:** Modify `internal/audio/pactl_info.go`, `internal/audio/pactl_info_test.go`, `internal/audio/pactl_response.go`, `internal/audio/discovery.go`, `internal/audio/discovery_test.go`, and `README.md`.
- **Dependency:** Task [005-1](task-005-1-device-level-and-mute.md), which adds normalized per-device state.

## Interfaces

- **Consumes:** `Device.LevelPercent *float64`, `Device.Muted *bool`, existing `Discover(ctx context.Context) (Snapshot, error)`, and existing `decodePactlList`.
- **Produces:** Extend `Snapshot` with `DefaultOutputID string` and `DefaultInputID string`. An empty string means no eligible default was resolved. Add private `pactlInfo` fields `backendLabel`, `defaultSinkName`, and `defaultSourceName`; add `decodePactlInfo(data []byte) (pactlInfo, error)` and `pactlDeviceID(direction Direction, backendName string) string`.

## Behavior

- Parse the existing `pactl --format=json info` response's `server_name` as today, and additionally read optional `default_sink_name` and `default_source_name`. Default names are independent optional values: missing, null, blank, or non-string values leave only that direction's default unresolved and do not invalidate a valid backend identity.
- Resolve each default by matching its backend name to an eligible device in the corresponding direction. Share `pactlDeviceID` between endpoint ID creation and default resolution. Never match by display name, infer a default from list order, or resolve across directions.
- Sink monitors excluded from inputs cannot become the default input. A default missing from the relevant device listing remains unset; do not substitute a fallback. A missing default in one direction does not affect the other direction.
- Preserve the existing three pactl calls, their order, the shared deadline, error classifications, cancellation checks, and endpoint ordering. Publish the full device list and resolved IDs only after all queries/decoding and the final context check succeed. On a later failure, return no devices or default IDs; retain the confirmed backend label where current discovery semantics do so.
- Consumers use normalized IDs and values only; do not change TUI rendering or claim that defaults imply playback/recording activity.

## Steps

- [ ] **Step 1: Write failing tests for info decoding and default resolution.** Adapt `TestDecodePactlBackend` to `TestDecodePactlInfo`, retaining all current `server_name` success/error cases. Add cases for optional `default_sink_name` and `default_source_name`, including absent, null, blank, and non-string values. In `internal/audio/discovery_test.go`, add `TestDiscoverDefaultDevices` and `TestDiscoverUnresolvedDefaults`: verify each direction resolves independently by backend identity despite duplicate display names and the same backend name used in both directions; verify absent/malformed defaults, wrong-direction-only matches, excluded sink monitors, disappeared endpoints, and empty lists produce empty unresolved IDs without fallback.
- [ ] **Step 2: Verify Red.** Run `go test ./internal/audio -run '^Test(DecodePactlInfo|Discover)' -count=1`. Expected: FAIL because snapshot/default interfaces and info fields are not yet implemented.
- [ ] **Step 3: Implement info decoding and normalized default IDs.** Introduce `pactlInfo` and `decodePactlInfo`; preserve strict PipeWire identification while treating default names as optional. Add snapshot IDs, factor the existing ID format into `pactlDeviceID`, and resolve only against successfully normalized devices in the matching direction.
- [ ] **Step 4: Test atomic publication and discovery failures.** Extend discovery tests with a valid first list followed by a source-query error or invalid response, and assert no devices, level/mute state, or default IDs are returned. Cover cancellation during a query and deadline expiry using a fake runner that waits on `ctx.Done()` and deterministic `testing/synctest` where supported; assert no partial device/default data. Keep the existing request-wide deadline and exact command-order assertions.
- [ ] **Step 5: Verify Green.** Run `go test ./internal/audio -run '^Test(DecodePactlInfo|Discover)' -count=1`. Expected: PASS, including backend identification, fresh listings, empty directions, error classification, cancellation, and deadline regressions.
- [ ] **Step 6: Update the README.** Clarify that `internal/audio` now reads actual levels, mute state, and defaults, while the TUI continues to show fixed illustrative examples and Knob remains read-only.
- [ ] **Step 7: Format and verify.** Run `gofmt -w internal/audio/pactl_info.go internal/audio/pactl_info_test.go internal/audio/pactl_response.go internal/audio/pactl_response_test.go internal/audio/discovery.go internal/audio/discovery_test.go`, then `go test ./... -count=1`. Expected: PASS.
- [ ] **Step 8: Perform the manual smoke check when available.** On Linux with PipeWire, compare the `audio.Discover` result with `pactl --format=json info`, `list sinks`, and `list sources` for output volume, input gain, mute in both directions, and defaults. Do not change system settings. If the environment lacks a supported audio session, record the smoke check as not run; automated tests must remain independent of pactl.

## Completion Criteria

- [ ] AC-003, AC-004, and AC-005 are covered by deterministic tests; AC-006 is run or explicitly recorded as unavailable.
- [ ] Discovery returns only normalized default IDs and publishes no partial device state on failure.
- [ ] `go test ./... -count=1` passes, with no real audio service required.
