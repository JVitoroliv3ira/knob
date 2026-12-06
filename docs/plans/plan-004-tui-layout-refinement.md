# SPEC-004 — TUI Layout Refinement Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:executing-plans` for direct execution or `superpowers:subagent-driven-development` if delegation is authorized. Steps use checkbox syntax for tracking. Implementation requires separate confirmation.

**Goal:** Give Knob a reusable header anchored at the viewport's top-left, a centered content panel, and a bottom-anchored footer, with a functional compact layout at 32 columns × 10 rows and the backend label presented in a footer badge.

**Architecture:** Bubble Tea keeps discovery, selection, and input in the existing model. Lip Gloss composes the header, content, and footer regions and centralizes their styles. The wordmark is anchored to the viewport's left edge while the content panel remains centered; the device list gets a row budget before rendering. The footer contains the keyboard shortcuts and a contrasting backend badge, wrapping the badge above the shortcuts when needed. The CLI uses Bubble Tea's alternate screen to anchor the frame to the actual viewport rather than the shell cursor.

**Tech Stack:** Go 1.25.0, Bubble Tea v1.3.10, Lip Gloss v1.1.0, `x/ansi` v0.10.1, and Go's standard `testing` package.

**Spec:** [SPEC-004 — TUI Layout Refinement](../specs/spec-004-tui-layout-refinement.md). Preserve [SPEC-003](../specs/spec-003-audio-device-listing.md) behavior except where SPEC-004 supersedes its layout and minimum-size requirements.

## Global Constraints

- Follow [AGENTS.md](../../AGENTS.md): Red–Green–Refactor, Go formatting, and deterministic tests without real audio hardware, services, or a terminal.
- Keep Bubble Tea for state and input and Lip Gloss for styling and layout. Promote the already pinned Lip Gloss version to a direct dependency; do not add or upgrade dependencies.
- Use `Knob`, `Terminal too small`, `Outputs`, `Inputs`, `Backend unavailable`, `50% (example)`, `Unmuted (example)`, `No output devices`, and `No input devices`. Keep the `❯` marker and active-tab brackets perceptible without color. No ASCII art or external image assets.
- Preserve one asynchronous snapshot, backend identification, device counts and order, per-tab selection, and the existing `j`, `k`, `Tab`, `q`, and `Ctrl+C` bindings. No refresh, modal navigation, new shortcuts, audio controls, actual device-state queries, default-device badges, or theme configuration.
- Do not commit without authorization. No audio package or backend changes.

## Review Focus

- Discovery finishes while the size warning is shown: keep the result and show it when the terminal grows (004-1).
- `Tab`, `j`, or `k` during the warning must not change hidden focus; `q` and `Ctrl+C` must still quit (004-1).
- Both tabs have multi-digit counts at 32×10: preserve the selected item, backend badge, and footer shortcuts (004-2/004-4).
- A selected name contains CJK, a joined emoji, and terminal controls: avoid grapheme splits, overflow, and emitted payloads (004-2).
- Either quit shortcut must return the user to the previous terminal buffer (004-3).
- The backend badge and shortcut footer must fit or wrap as specified at the minimum supported viewport (004-4).

## File Map

| Files | Responsibility |
| --- | --- |
| `internal/tui/layout.go`, `internal/tui/styles.go` | Viewport sizing, region composition, shared visual styles and dimensions |
| `internal/tui/view.go`, `internal/tui/view_test.go` | State presentation, tabs, device rows, terminal-cell fitting, selection window, footer badge and wrapping |
| `internal/tui/model.go`, `internal/tui/model_test.go` | Size guard for navigation, quit handling, selection and discovery regressions at 32×10 |
| `go.mod` | Declare Lip Gloss v1.1.0 as direct |
| `cmd/knob/main.go`, `cmd/knob/main_test.go` | Alternate-screen lifecycle and successful CLI exit |

## Tasks

- [ ] [004-1 — TUI frame and minimum size](../tasks/task-004-1-tui-frame-and-minimum-size.md)
- [ ] [004-2 — Responsive device list](../tasks/task-004-2-responsive-device-list.md) — after 004-1.
- [ ] [004-3 — Terminal viewport integration](../tasks/task-004-3-terminal-viewport-integration.md) — after 004-2.
- [ ] [004-4 — Footer badge and minimum viewport](../tasks/task-004-4-footer-and-minimum-size.md) — after 004-3.

## Validation

- Before implementation, run `go test ./... -count=1` and record the baseline. Some legacy assertions require a device list below the new minimum; replace those expectations with warning tests and carry truncation, sanitization, and scrolling coverage forward at supported sizes.
- 004-1 covers the shared layout, header, footer, limits, and model state. 004-2 covers centering, alignment, both layouts, and scrolling. 004-3 covers the real viewport lifecycle and clean exit. 004-4 covers the backend badge, footer wrapping, and 32×10 minimum viewport.
- Run `go test ./... -count=1`, `go test -race ./...`, `go vet ./...`, `go build ./...`, `gofmt -l cmd internal`, and `git diff --check`. Expect zero exit codes and no formatting or whitespace issues in the changed files; report any pre-existing failures separately.
- **Manual smoke:** run `go run ./cmd/knob` in an interactive terminal, ideally with PipeWire. Verify the prominent wordmark, backend badge contrast and legibility without color, and bottom-anchored shortcuts at wide and compact sizes. Resize through `32×10`, `31×10`, and `32×9`; verify the warning, selection and tab restoration, and shell restoration on both quit keys. Report unrun checks separately.
- **Rollback:** revert only implementation changes for SPEC-004; no persisted data or service configuration changes. Preserve the existing spec and unrelated work.
