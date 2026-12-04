# SPEC-001 — Project Bootstrap Implementation Plan

> **For implementers:** Use `superpowers:executing-plans` for direct execution or `superpowers:subagent-driven-development` if a subagent tool is available. Follow TDD and use the checkboxes to track progress.

**Goal:** Deliver a `knob` executable that opens a minimal TUI, displays `Knob`, and exits cleanly from the keyboard without relying on audio devices or services.

**Architecture:** `cmd/knob` starts the Bubble Tea program and turns its result into a process exit code. `internal/tui` owns Model–Update–View and does not depend on the CLI or an audio backend.

**Tech Stack:** Go 1.25.0 or newer (proposed minimum), Bubble Tea v1.3.10, and Lip Gloss v1.1.0. Tests use Go's standard library.

**Spec:** [SPEC-001 — Project bootstrap](../specs/spec-001-project-bootstrap.md). This plan implements the spec without changing it.

## Global Constraints

- Follow [AGENTS.md](../../AGENTS.md), including the Red–Green–Refactor cycle and standard Go formatting.
- Follow Bubble Tea's Model–Update–View pattern. Keep Bubble Tea and Lip Gloss as the only direct third-party dependencies.
- Do not add audio functionality, a placeholder audio package, backend abstractions, a Makefile, or packaging infrastructure. Leave SPEC-002 and SPEC-003 unchanged.
- **Proposed defaults:** Display `Knob`. Pressing `q` or `Ctrl+C` exits with status 0; other keys leave the TUI open. If `Program.Run()` fails, report the error to stderr and exit with status 1. The spec does not prescribe keys or exit codes.

## Review Focus

- **Terminal without color:** The title remains readable without ANSI styling (001-1).
- **Unbound key:** Pressing `x` does not quit (001-1 and 001-2).
- **Keyboard exit:** Keyboard input ends the running Bubble Tea program, not just the model update (001-2).
- **Program failure:** The CLI reports errors and returns a nonzero status (001-2).
- **No audio service:** The TUI still opens and exits normally (001-2).

## Tasks

1. [Task 001-1 — Go module and TUI model](../tasks/task-001-1-go-module-and-tui-model.md)
2. [Task 001-2 — CLI, documentation, and verification](../tasks/task-001-2-cli-documentation-and-verification.md) — depends on 001-1.

## Validation

- **Module and build (AC-001–002):** `go list -m` prints `github.com/JVitoroliv3ira/knob`. `go build -o ./knob ./cmd/knob` exits with status 0 and creates the executable.
- **Tests and code quality (AC-006–009):** `go test ./...` and `go vet ./...` exit with status 0. `gofmt -l cmd internal` lists no files. `git diff --check` reports no whitespace errors.
- **Interactive smoke test (AC-003–005, AC-010–011):** Follow the README commands from an interactive terminal without an audio service. Check that `Knob` appears, `x` leaves the program running, and `q` returns control to the shell with status 0. Repeat with `Ctrl+C`. Confirm in code that Lip Gloss renders the title without making the smoke test depend on terminal color support.
- **Rollback:** Before integration, discard only the isolated implementation branch and preserve preexisting work. After integration, revert the bootstrap commits. There are no data migrations or persistent state to undo. Remove the generated local executable separately if needed.

**Execution recommendation:** Run tasks 001-1 and 001-2 in order in one session.
