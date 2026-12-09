# SPEC-006 — Audio Device State Display Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:executing-plans` for direct execution or `superpowers:subagent-driven-development` if delegation is authorized. Steps use checkbox syntax for tracking.

**Goal:** Replace the TUI's fixed examples with configured volume, gain, mute, and default-device indicators from the startup snapshot.

**Architecture:** Render normalized `audio.Device` state in the existing per-device block and match each direction's default by its normalized snapshot ID. The TUI model already stores the full snapshot and partitions its devices by direction; keep the discovery, update, and frame contracts unchanged.

**Tech Stack:** Go 1.25.0, Bubble Tea, Lip Gloss, `x/ansi`, Go standard-library tests. No new dependencies.

**Spec:** [SPEC-006 — Audio device state display](../specs/spec-006-audio-device-state-display.md).

## Global Constraints

- Render only the normalized snapshot from the single startup discovery. Do not parse backend data or IDs.
- Keep the application read-only: no control of volume, gain, mute, or defaults; no activity detection, refresh, polling, or live updates.
- Preserve order, initial focus, keyboard navigation, scrolling, resizing, loading, empty, failure, and quit behavior. No new shortcuts or backends.
- Preserve the 48-column standard breakpoint and 32×10 minimum. Truncate the sanitized name before clipping markers or labels; retain the footer and size warning.
- Use the existing Go, Bubble Tea, Lip Gloss, and ANSI tooling without new dependencies. Follow [AGENTS.md](../../AGENTS.md), including Red–Green–Refactor and deterministic tests that do not require hardware, an audio service, or `pactl`.

## Review Focus

- Optional values are independent: nil level with known mute and known level with nil mute must not hide known state or turn it into `0%`/`Unmuted` (006-1, `TestDeviceStateLabels`).
- Negative or non-finite level must read as unknown; a very large finite percentage must still fit as text, not change the width of the bar (006-1, `TestDeviceStateLabels`).
- Duplicate names and IDs reused across directions in a fake must not cause a match against the opposite direction's default (006-2, `TestDefaultDeviceMarker`).
- In the minimum viewport, a long Unicode name must not clip `[Default]`, `❯`, level, mute, or the footer, even when tabs wrap (006-2, `TestDefaultDeviceMarker`).
- Resizing below the minimum and back must preserve both the viewed snapshot and keyboard focus without another discovery (006-2, `TestLoadedDeviceState`).

## File Map

| Files | Responsibility |
| --- | --- |
| `internal/tui/view.go` | Format and render level, mute, bar, and default marker in the existing device window. |
| `internal/tui/view_test.go` | Cover state labels, bar fill, default identity, and fit in compact and standard views. |
| `internal/tui/model_test.go` | Feed a fake discovery outcome through `Init`, `Update`, and `View`; verify behavior through navigation and resize. |
| `README.md` | Replace the description of fixed examples with the snapshot-based, read-only display. |

Leave `internal/audio`, `internal/tui/model.go`, `internal/tui/layout.go`, and `cmd/knob` unchanged.

## Tasks

- [ ] [006-1 — Render device level and mute](../tasks/task-006-1-render-device-level-and-mute.md).
- [ ] [006-2 — Render default device](../tasks/task-006-2-render-default-device.md) — depends on 006-1.

## Acceptance Coverage

- **AC-001:** Task 006-1 covers both directions, fractional and amplified values, muted levels, zero, and independent unknown fields.
- **AC-002:** Task 006-2 checks identity and direction even with duplicate names, no fallback, and the distinction between default and focus.
- **AC-003:** Task 006-1 covers the bar, standard column alignment, and compact layout; Task 006-2 protects markers and other indicators in the minimum viewport and tests the size warning.
- **AC-004:** Task 006-2 exercises the Bubble Tea flow with one fake discovery; final suite covers existing regressions. Record the optional smoke check as unavailable if there is no supported session.

## Validation

- Record the baseline with `go test ./... -count=1`. Each task then runs its focused tests in Red and Green.
- Run `go test ./... -count=1`, `go test -race ./...`, `go vet ./...`, `go build ./...`, `gofmt -l cmd internal`, and `git diff --check`. Expect successful exit codes and no files listed by `gofmt -l`.
- **Manual smoke (when available):** In a supported Linux PipeWire session, compare both tabs in `go run ./cmd/knob` with `pactl --format=json info`, `pactl --format=json list sinks`, and `pactl --format=json list sources` captured near launch. Compare channel averages, mute, and defaults without changing settings. Check focus and 32×10. If no supported session is available, record the check as not run.
- **Rollback:** Revert only the SPEC-006 TUI, test, and README changes. There is no persisted or system state to restore.
