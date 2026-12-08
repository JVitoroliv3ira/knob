# Task 005-1 — Per-device level and mute state

- **Plan:** [SPEC-005 implementation plan](../plans/plan-005-audio-device-state.md)
- **Spec:** [SPEC-005](../specs/spec-005-audio-device-state.md), FR-001, FR-002, FR-004, NFR-001, NFR-003, AC-001, AC-002
- **Files:** Modify `internal/audio/device.go`, `internal/audio/pactl_response.go`, and `internal/audio/pactl_response_test.go`.
- **Dependency:** None; implement before Task 005-2.

## Interfaces

- **Consumes:** Existing `Direction`, `Device`, and `decodePactlList(ctx context.Context, data []byte, direction Direction) ([]Device, error)`.
- **Produces:** Extend `Device` with `LevelPercent *float64` and `Muted *bool`. `LevelPercent` is the configured output volume for `Output` and configured input gain for `Input`. A nil pointer means unknown; a pointer to `0` or `false` is a known value. Keep the decoder signature and endpoint identity contract unchanged.

## Behavior

- Parse the existing `volume` and `mute` fields from each pactl sink/source JSON entry; do not add backend queries.
- A device-level percentage is the arithmetic mean of all channel `value_percent` values. Parse backend percentage strings as numeric percentages, preserve values above 100%, and retain fractional averages rather than rounding to an integer.
- If `volume` is absent, null, empty, malformed, or any channel lacks a valid percentage, return unknown level for the device; never average only the remaining channels.
- `mute` is known only when it is a JSON boolean. Missing, null, or another JSON type yields unknown mute. JSON `false` is known unmuted.
- Level and mute are independent: malformed optional state must not discard an otherwise valid endpoint or its other valid state. Existing required endpoint fields, monitor filtering, order, IDs, and structural-error handling remain unchanged.

## Steps

- [ ] **Step 1: Write failing table-driven decoder tests.** Add `TestDecodePactlListDeviceState` and `TestDecodePactlListUnknownState` to `internal/audio/pactl_response_test.go`. Assert: output at 25%; output channel values 80% and 140% average to 110%; channel values 40% and 41% average to 40.5%; muted input with 40%/60% reports 50% and muted; unmuted input at 0% reports known zero and false; muted output at 70% reports 70% and true; invalid/missing level with valid mute keeps mute; and valid level with missing/null/non-boolean mute keeps level while mute is unknown. Assert unknown pointers are nil and valid pointers contain the expected values.
- [ ] **Step 2: Verify Red.** Run `go test ./internal/audio -run '^TestDecodePactlList' -count=1`. Expected: FAIL because `Device` does not expose normalized level/mute state and the decoder does not populate it.
- [ ] **Step 3: Implement the normalized fields and optional-state parsing.** Add the two pointer fields in `internal/audio/device.go`; parse channel percentages and boolean mute values in `internal/audio/pactl_response.go`. Keep unknown optional fields non-fatal and do not change mandatory-field validation.
- [ ] **Step 4: Verify Green and regressions.** Run `go test ./internal/audio -run '^TestDecodePactlList' -count=1`. Expected: PASS, including existing identity, order, monitor-filtering, cancellation, and malformed-response tests selected by the prefix.
- [ ] **Step 5: Format and run package tests.** Run `gofmt -w internal/audio/device.go internal/audio/pactl_response.go internal/audio/pactl_response_test.go`, then `go test ./internal/audio -count=1`. Expected: PASS.

## Completion Criteria

- [ ] AC-001 and AC-002 are covered by deterministic decoder tests.
- [ ] Existing endpoint normalization and discovery contracts remain unchanged.
- [ ] No test invokes pactl or requires an audio session.
