# SPEC-005 — Audio Device State Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:executing-plans` for direct execution or `superpowers:subagent-driven-development` if delegation is authorized. Steps use checkbox syntax for tracking.

**Goal:** Extend the audio snapshot with each output's configured volume, each input's configured gain, mute state for both directions, and the system default output and input.

**Architecture:** Keep backend querying, parsing, identity matching, and normalization inside `internal/audio`. Enrich the existing normalized `Device` and `Snapshot` values while reusing the existing three `pactl` queries and preserving the current discovery API and failure guarantees. The TUI remains unchanged and continues to render illustrative examples.

**Tech Stack:** Go 1.25.0, `pactl --format=json`, Go standard library (`encoding/json`, `strconv`, `testing`). No new dependencies.

**Spec:** [SPEC-005 — Audio device state](../specs/spec-005-audio-device-state.md), building on [SPEC-002](../specs/spec-002-audio-device-discovery.md) and [SPEC-003](../specs/spec-003-audio-device-listing.md).

## Global Constraints

- Follow [AGENTS.md](../../AGENTS.md), including TDD, Go formatting, and deterministic tests without hardware, an audio service, or a local `pactl` executable.
- Support only the existing Linux PipeWire setup via `pipewire-pulse`; add no backend, fallback, dependency, or audio-setting mutation.
- Reuse, in order, `pactl --format=json info`, `pactl --format=json list sinks`, and `pactl --format=json list sources` under the current shared five-second timeout, capped by caller cancellation/deadline.
- Preserve endpoint order, normalized IDs, sink-monitor exclusion, error classification, and all-or-nothing device data on query failure. Optional state may be unknown without invalidating an otherwise valid endpoint.
- Expose normalized data only. Do not change TUI rendering, its example labels, discovery invocation count, or persistence behavior.

## Review Focus

- A missing or malformed channel percentage must not silently produce a partial average; cover in Task 005-1.
- JSON `false`, numeric zero, and unknown values must remain distinguishable; cover in Task 005-1.
- Duplicate display names and the same backend name across directions must not resolve a default to the wrong device; cover in Task 005-2.
- A default disappearing between `info` and the listing, or being an excluded sink monitor, must not trigger a fallback; cover in Task 005-2.
- A late query failure, cancellation, or deadline expiry must not leak device state or default IDs collected earlier; cover in Task 005-2.

## File Map

| Files | Responsibility |
| --- | --- |
| `internal/audio/device.go` | Add normalized optional per-device state. |
| `internal/audio/pactl_response.go`, `internal/audio/pactl_response_test.go` | Parse optional level/mute fields from existing sink/source listing payloads and test channel normalization. |
| `internal/audio/pactl_info.go`, `internal/audio/pactl_info_test.go` | Parse PipeWire identity and optional backend default names from the existing info payload. |
| `internal/audio/discovery.go`, `internal/audio/discovery_test.go` | Add normalized default IDs to `Snapshot`, resolve them against eligible devices, and preserve atomic discovery semantics. |
| `README.md` | Clarify that audio state is read by the audio layer while the TUI still shows examples and the app remains read-only. |

## Tasks

- [ ] [005-1 — Per-device level and mute state](../tasks/task-005-1-device-level-and-mute.md)
- [ ] [005-2 — Default devices and complete snapshot](../tasks/task-005-2-default-devices-and-snapshot.md) — depends on 005-1.

## Acceptance Coverage

- **AC-001 and AC-002:** Task 005-1 tests per-output volume, per-input gain, channel averaging, values above 100%, mute in both directions, and independently unknown fields.
- **AC-003 and AC-004:** Task 005-2 tests identity-based defaults, duplicate display names, direction separation, missing/malformed/disappearing/excluded defaults, and empty snapshots.
- **AC-005:** Both tasks use fakes/fixtures; Task 005-2 verifies failures, cancellation, and deadline behavior without partial state.
- **AC-006:** Task 005-2 documents a manual PipeWire smoke check; report it as not run when a supported session is unavailable.
- **NFR-001:** Both tasks keep backend-specific data within `internal/audio`.
- **NFR-002:** Task 005-2 preserves existing discovery timeout/error behavior and atomic publication.
- **NFR-003:** Both tasks use deterministic standard-library tests; no test invokes real pactl.

## Validation

- Before implementation, run `go test ./... -count=1` and record the baseline.
- Each task follows Red–Green–Refactor and runs its focused tests before and after implementation.
- Final checks: `go test ./... -count=1`, `go test -race ./...`, `go vet ./...`, `go build ./...`, `gofmt -l cmd internal`, and `git diff --check`. All commands must exit successfully; `gofmt -l` should print no changed Go files.
- **Manual smoke (AC-006):** On Linux with PipeWire, compare the `audio.Discover` snapshot against the session's `pactl --format=json info`, `list sinks`, and `list sources` values. Verify level, mute, and defaults without changing settings. Do not use the TUI examples as evidence of actual values. Record unavailable smoke checks as not run.
- **Rollback:** Revert only the files changed for SPEC-005. The feature has no persistent data or system configuration to restore.
