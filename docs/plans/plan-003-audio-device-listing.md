# SPEC-003 — Audio Device Listing Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:executing-plans` for direct execution or `superpowers:subagent-driven-development` if delegation is authorized. Steps use checkbox syntax for tracking.

**Goal:** Show the current session’s outputs and inputs in a read-only, keyboard-driven TUI with a verified backend label and clearly marked volume and mute examples.

**Architecture:** `internal/audio` identifies the server and discovers normalized endpoints under one request deadline. The CLI injects discovery and owns cancellation. The TUI loads one snapshot asynchronously, keeps a selection per tab, and renders a size-aware viewport without knowing how the backend is queried.

**Tech Stack:** Go 1.25.0+, Bubble Tea v1.3.10, Lip Gloss v1.1.0, and the already pinned `x/ansi v0.10.1` for terminal-cell measurement and truncation. Tests use Go’s standard `testing` package.

**Spec:** [SPEC-003 — Audio device listing](../specs/spec-003-audio-device-listing.md), building on [SPEC-002](../specs/spec-002-audio-device-discovery.md) and [SPEC-001](../specs/spec-001-project-bootstrap.md).

## Global Constraints

- Follow [AGENTS.md](../../AGENTS.md), including Red–Green–Refactor, Go formatting, and deterministic tests that do not require hardware, an audio service, or a local `pactl`.
- Support Linux with PipeWire, `pipewire-pulse`, and `pactl` with JSON output. Confirm PipeWire before listing. If identification fails or returns an unsupported server, show `Backend unavailable` and an error, not a list. After confirmation, retain `PipeWire` on a later listing failure without exposing partial endpoints.
- Run only `pactl --format=json info`, `pactl --format=json list sinks`, and `pactl --format=json list sources`, in that order under the existing five-second deadline, capped by the caller deadline. Ignore default-device metadata from `info`. Preserve endpoint order, normalization, and sink-monitor exclusion.
- Load only once at startup. No refresh, polling, fallback, additional backends, or audio mutations. Do not query or show actual volume, mute, device usage, or defaults. Keep `Device` unchanged; examples are view text only.
- Use the spec’s copy: `knob`, `Outputs`, `Inputs`, `50% (example)`, `Unmuted (example)`, `No output devices`, and `No input devices`. Use `❯` for selection and brackets for the active tab so neither depends on color. Keep `j`, `k`, `Tab`, `q`, and `Ctrl+C` as the listing controls.

## Review Focus

- Native PulseAudio or a malformed identity response must stop discovery before either list (003-1).
- Failure in the second endpoint query must discard the first list while retaining a confirmed label (003-1, 003-2).
- Quitting while the discovery command is in flight must cancel its context (003-2).
- Duplicate display names remain separate; switching through an empty tab preserves the other tab’s selection (003-2).
- Wide characters, embedded terminal controls, and a resize with the last endpoint selected must not cause overflow or hide selection (003-3).

## File Map

| Files | Responsibility |
| --- | --- |
| `internal/audio/discovery.go`, `internal/audio/discovery_test.go` | Snapshot contract, command order, error and cancellation semantics |
| `internal/audio/pactl_info.go` | Validate the `server_name` field in the backend response |
| `internal/tui/model.go`, `internal/tui/model_test.go` | Async loading, per-tab navigation, terminal size |
| `internal/tui/view.go`, `internal/tui/view_test.go` | View copy, terminal-cell layout and viewport |
| `cmd/knob/main.go`, `cmd/knob/main_test.go` | Discovery injection and lifetime, program exit behavior |
| `go.mod`, `README.md` | Promote the already pinned `x/ansi` dependency; document runtime and controls |

## Tasks

- [ ] [003-1 — Backend identification and snapshot](../tasks/task-003-1-backend-identification-and-snapshot.md)
- [ ] [003-2 — TUI loading, navigation, and CLI](../tasks/task-003-2-tui-loading-navigation-and-cli.md) — needs 003-1.
- [ ] [003-3 — Responsive device list](../tasks/task-003-3-responsive-device-list.md) — needs 003-2.

## Validation

- **AC-001–007:** The audio task verifies the backend, normalized endpoints, and failed snapshots. The TUI/CLI task verifies selection, states, examples, and the absence of repeat requests. The layout task verifies resizing and scrolling.
- Run `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./...`, `gofmt -l cmd internal`, and `git diff --check`. All must exit zero; the last two should produce no output.
- **Manual smoke:** In an interactive Linux PipeWire session, compare `pactl --format=json info` and the sink/source listings with `go run ./cmd/knob`, excluding sink monitors by metadata. Verify both tabs, examples, selection, compact layout, scrolling, and quitting with `q` and `Ctrl+C`. In a separate environment without the service, verify a readable error, `Backend unavailable`, no partial list, and normal quit. Report unavailable smoke checks as not run.
- **Rollback:** Revert only this feature’s changes; there is no persisted state or service configuration to restore. Commit only if authorized.
