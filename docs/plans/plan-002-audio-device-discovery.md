# SPEC-002 — Audio Device Discovery Implementation Plan

> **For implementers:** Use `superpowers:executing-plans` for direct execution or `superpowers:subagent-driven-development` if delegation is authorized. Follow TDD and use the task checkboxes to track progress.

**Goal:** Discover the inputs and outputs exposed by the current Linux PipeWire session and return a fresh normalized list or a distinguishable error, never a partial list.

**Architecture:** `internal/audio` owns the consumer contract, backend selection, and normalization. Its Linux path runs two read-only `pactl` queries under one deadline and returns devices only when both queries and their responses succeed.

**Tech Stack:** Go 1.25.0+, the Go standard library, and `pactl` with JSON output support at runtime. No new Go dependencies.

**Spec:** [SPEC-002 — Audio device discovery](../specs/spec-002-audio-device-discovery.md). This plan implements the spec without changing it.

## Global Constraints

- Follow [AGENTS.md](../../AGENTS.md), including Red–Green–Refactor. Automated tests use Go's `testing` package, fixtures, and fakes without audio hardware, an audio service, or a local `pactl` executable.
- Support Linux with a reachable `pipewire-pulse` service in the current session. Linux makes `pactl` eligible; command lookup and successful queries establish availability. Do not add a server-brand probe, another backend, or a fallback.
- Run only `pactl --format=json list sinks` and `pactl --format=json list sources` for discovery. Do not change settings or start or configure services.
- Do not add CLI or TUI integration, polling, subscriptions, volume, mute, default-device state, or persistent IDs.
- **Proposed defaults:** Use a 5-second overall deadline bounded by any earlier caller deadline. Query sinks first, then sources, and fail fast. Use the backend name for identity and the description for display, falling back to the backend name for absent, null, or blank descriptions. Result order is not part of the contract.

## Review Focus

- **Monitor-like names:** Exclude genuine monitors by metadata while retaining virtual inputs with `.monitor` names (002-1).
- **Colliding labels and reordered lists:** IDs remain distinct across directions and stable when list order changes (002-1).
- **Malformed success payload:** `null`, malformed entries, and trailing JSON are errors, not empty or partial successes (002-1 and 002-2).
- **Session changes:** Discover both directions afresh on every call (002-2).
- **Cancellation after sinks succeed:** Interrupting the source query returns no outputs (002-2).

## Tasks

1. [Task 002-1 — Audio device model and `pactl` response normalization](../tasks/task-002-1-audio-device-model-and-pactl-normalization.md)
2. [Task 002-2 — Audio discovery and verification](../tasks/task-002-2-audio-discovery-and-verification.md) — depends on 002-1.

## Validation

- **Normalization and identity (AC-001–003):** Run `go test ./internal/audio -run '^TestDecodePactlList'` and the discovery tests for empty directions.
- **Discovery failures (AC-004–006):** Run `go test ./internal/audio -run '^TestDiscover'`. Verify fresh queries, distinct errors, no fallback, no partial results, and one cancellable request deadline.
- **Regression checks:** Run `go test ./...`, `go test -race ./internal/audio`, `go vet ./...`, `go build ./...`, `gofmt -l cmd internal`, and `git diff --check`. The last two checks should produce no output.
- **Manual smoke check (AC-007):** On Linux with PipeWire and `pipewire-pulse`, compare two calls to `Discover(context.Background())` from a temporary Go test against the raw `pactl` JSON listings. Independently cross-check monitor relationships with `pactl list sources`. Compare names and directions without assuming order, and verify IDs are distinct and stable for unchanged endpoints. Remove the temporary test afterward. Report AC-007 as not run if the supported session is unavailable.
- **Rollback:** Revert only the discovery changes. Preserve existing spec edits. There is no persisted state or service configuration to restore.

**Execution recommendation:** Run tasks 002-1 and 002-2 in order in one session.
