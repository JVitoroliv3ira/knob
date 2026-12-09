# Task 006-2 — Render default device

- **Plan:** [SPEC-006 implementation plan](../plans/plan-006-audio-device-state-display.md)
- **Spec:** [SPEC-006](../specs/spec-006-audio-device-state-display.md), FR-003, FR-004, NFR-001–002, AC-002–004.
- **Files:** Modify `internal/tui/view.go`, `internal/tui/view_test.go`, `internal/tui/model_test.go`, and `README.md`.
- **Dependency:** [006-1 — Render device level and mute](task-006-1-render-device-level-and-mute.md).

## Interfaces

- **Consumes:** `audio.Snapshot.DefaultOutputID string`, `audio.Snapshot.DefaultInputID string`, `audio.Device.ID string`, `audio.Device.Direction`, and the device rows from Task 006-1.
- **Produces:** A `[Default]` prefix followed by one space on the matching row in `renderListing(m model, l frameLayout, rows int) string`. No new exported API, action, or query.

## Behavior

- Select the active direction's ID once: Outputs use `DefaultOutputID`; Inputs use `DefaultInputID`. Mark only a matching ID in that direction when the selected default ID is non-empty. IDs are opaque. Do not match names, move focus, reorder items, or choose a fallback.
- Compose the row as focus prefix, optional `[Default]` followed by one space, then the sanitized name. Reserve both prefixes before applying `fit` to the name in either layout. Preserve the level/mute columns and device-window capacity of Task 006-1.

## Steps

- [ ] **Red — add table-driven `TestDefaultDeviceMarker`.** In a standard viewport, use two outputs named `Same` with IDs `o1` and `o2`, levels `25%` and `110%`, and focus on `o1`; set `DefaultOutputID: "o2"`. Assert `❯ Same` is followed by `Volume: 25%`, `[Default] Same` by `Volume: 110%`, and no line contains both markers initially. Use two inputs with IDs `o2` and `i2`, equal names, and distinct gains (`0%` and `40.5%`); set `DefaultInputID: "i2"` and verify only `i2` is marked in Inputs. For each direction, verify an empty default ID (even with an empty device ID in the fixture) or a non-empty unmatched default ID yields no marker in that tab and leaves the other tab's matching marker intact.
- [ ] **Red — extend `TestDefaultDeviceMarker` for the minimum viewport.** At `32×10`, use 10,000 outputs and 10,000 inputs so the combined tab line exceeds 32 cells and wraps. Focus a matching default whose name starts with a wide Unicode grapheme and is too long to fit. Assert the full `❯ [Default]` and a separating space before the truncated name, full mute and level labels, both tabs, backend badge, shortcuts on the final row, ten rows, and no row wider than 32 cells. Strip ANSI for text assertions and measure width with `ansi.StringWidth`.
- [ ] **Red — add `TestLoadedDeviceState`.** Inject a fake `DiscoverFunc` into `New`. Return `PipeWire`, two outputs (`Headphones` at `25%` unmuted; default `Speakers` at `110%` muted) and two inputs (`Webcam mic` with unknown gain and mute; default `Desk mic` at `40.5%` unmuted). Apply `Init`'s message via `Update`. Check Outputs starts with `❯ Headphones` and `[Default] Speakers`, with the corresponding volume/mute labels. Send `j` and check `❯ [Default] Speakers` while the output default remains unique. Send `Tab`, verify `Webcam mic` has focus and `[Default] Desk mic` appears with `Gain: 40.5%`; verify the webcam's `Gain: unknown` and `Mute unknown`. Focus the input default with `j`, resize to `31×10`, and verify the size warning replaces the listing. Resize back to `32×10`; require the Inputs tab, `❯ [Default] Desk mic`, `Gain: 40.5%`, and `Unmuted`. Assert `j`, `Tab`, and resize return no commands and the fake was called exactly once.
- [ ] **Verify Red.** Run `go test ./internal/tui -run '^Test(DefaultDeviceMarker|LoadedDeviceState)$' -count=1`. Expect failures for missing default indicators, not compilation errors.
- [ ] **Green — render the default prefix.** Implement direction/ID matching and name fitting in the existing `renderListing` loop. Do not change the model or audio package. Repeat the focused command and expect PASS.
- [ ] **Update the README.** Replace the sentence about fixed examples with a description of volume, gain, mute, and defaults from the initial snapshot. State that Knob neither changes audio settings nor refreshes values while running.
- [ ] **Verify Green and regressions.** Format edited Go files with `gofmt -w internal/tui/view.go internal/tui/view_test.go internal/tui/model_test.go`. Run `go test ./... -count=1`, `go test -race ./...`, `go vet ./...`, `go build ./...`, `gofmt -l cmd internal`, and `git diff --check`. Expect all commands to succeed and the last two to print no issues.
- [ ] **Smoke check if available.** Follow the read-only PipeWire comparison in the plan. Record the result or why it was not run.

## Completion Criteria

- [ ] AC-002 and AC-003 are covered for standard and compact layouts, including independent default and focus markers.
- [ ] AC-004 passes with a fake discovery function, and existing layout and navigation tests still pass.
- [ ] The README describes the read-only snapshot and no longer mentions fixed examples.
