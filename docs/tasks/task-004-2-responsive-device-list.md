# Task 004-2 — Responsive device list

- **Plan:** [SPEC-004 implementation plan](../plans/plan-004-tui-layout-refinement.md)
- **Prerequisite:** [004-1 — TUI frame and minimum size](task-004-1-tui-frame-and-minimum-size.md)
- **Files:** Modify `internal/tui/view.go`, `internal/tui/view_test.go`, `internal/tui/layout.go`, and `internal/tui/styles.go`.

## Interfaces

- Consumes `frameLayout.panelWidth`, the 48-cell standard/compact breakpoint, and the row budget from `frameLayout.bodyRows(header, footer string) int`.
- Produces `renderListing(m model, l frameLayout, rows int) string`. The function does not update the model, issue commands, or query the audio backend. Remove the obsolete renderer and its unused `offset` once no callers remain.

## Steps

- [ ] **Red — compact:** In `TestCompactDeviceList`, assert that `24×8` shows `Knob`, both tabs with counts, `❯` next to the selected name, both complete example labels, and the footer on line 8, with no line wider than 24 cells. Include 100 inputs and 100 outputs to exercise the two-line tab bar and run with each tab active. Include empty tabs and assert the correct `No output devices` or `No input devices` message and zero count.
- [ ] **Red — standard:** In `TestStandardDeviceColumns`, at `48×8` and `120×24`, assert the exact half-filled bar `██████████░░░░░░░░░░`, the common start column for status and percentage, a blank row between visible devices, and no overflow. At 120 columns verify that the 72-cell panel has equal left/right margin, within one cell.
- [ ] **Red — scroll and sanitize:** In `TestResponsiveSanitizesAndScrolls`, use at least 12 devices, navigate to the last, shrink from `80×24` to `24×8`, navigate back to the first, and expand. Check that the selected endpoint is visible at every size. Include a long name with CJK, a joined emoji, tabs, a newline, and an escape sequence with a recognizable payload; assert no split grapheme, no extra row from the name, and no injected sequence in the raw output. Measure cells with `ansi.StringWidth` and inspect visible text with `ansi.Strip`.
- [ ] **Verify Red:** Run `go test ./internal/tui -run 'Test(CompactDeviceList|StandardDeviceColumns|ResponsiveSanitizesAndScrolls)$' -count=1`. Expect failures for the missing layout behavior, not compilation errors.
- [ ] **Green — tabs and devices:** Show tab names and counts with an active delimiter. In compact mode use `[Outputs (2)] Inputs (1)` when it fits, otherwise use one tab per line; retain full ordinary counts. Compact device rows occupy three lines (marker/name, `Unmuted (example)`, `50% (example)`) with no spacer or volume bar. Standard device rows occupy two lines (name/status, bar/percentage), with a two-cell gap and a right column as wide as `Unmuted (example)`. Separate visible standard items with one blank line. Sanitize backend labels, errors, and names before styling; fit dynamic text using `ansi.Truncate(s, width, "…")` without subtracting another cell for the ellipsis.
- [ ] **Green — viewport:** Subtract the measured tab height from the row budget, then compute the number of whole device blocks that fit (including the spaces between standard blocks). Render a contiguous window in source order, clamped to the list and containing the selection. Do not clip the finished frame or mutate navigation state.
- [ ] **Verify Green:** Format changed Go files, repeat the focused command, and run `go test ./internal/tui -count=1`. Expect both to pass.
