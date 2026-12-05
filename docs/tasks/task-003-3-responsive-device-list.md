# Task 003-3 — Responsive device list

- **Plan:** [SPEC-003 implementation plan](../plans/plan-003-audio-device-listing.md)
- **Prerequisite:** [Task 003-2](task-003-2-tui-loading-navigation-and-cli.md)
- **Files:** Modify `internal/tui/model.go`, `internal/tui/view.go`, `internal/tui/view_test.go`, `go.mod`, and `README.md`.

## Interfaces

- Consumes the listing model and view from 003-2. `Update` additionally handles `tea.WindowSizeMsg`; the public interfaces and keyboard bindings do not change.

## Steps

- [ ] Write layout tests using explicit window sizes. At `80×24`, expect two lines per device (name/mute, bar/volume), with equal bar segments. At `20×10` and `13×12`, use a long name containing CJK and emoji; assert no line exceeds terminal cell width, `50% (example)` remains intact, the bar can be omitted, and the brackets and marker remain perceptible without ANSI. At `9×24`, expect the volume copy to wrap without overflow. With a tab, newline, and escape sequence in a device name, assert that no extra row or injected control sequence is emitted.
- [ ] Test a list of at least 12 devices. Navigate to the end, shrink to `20×6`, and assert the selected endpoint remains visible within the height budget. Expand, switch tabs and return, then navigate back to the first device; the viewport follows selection. At `1×1`, preserve the marker without overflow or panic.
- [ ] Run `go test ./internal/tui -count=1`. Expect Red on compact dimensions and selection outside the visible area.
- [ ] Track width and height, defaulting to `80×24` before a size message and clamping received dimensions to at least one cell/line. Measure terminal cells with the already pinned `x/ansi v0.10.1`; promote it to a direct dependency without changing its version. Strip escapes from external text and replace controls with spaces before measurement. Truncate long names without splitting grapheme clusters.
- [ ] Use two lines per device at widths of at least 32 cells; use an even bar width up to 20, omitting it if fewer than two cells remain after reserving volume text. At narrower widths, stack name, mute, and volume without the bar. Wrap static labels only when needed, including header, tab bar, and help. Budget the fixed lines before choosing a contiguous device window that includes the selection; at very small heights, prioritize marker/name, then volume, then mute over chrome. Do not mutate the model from `View` or request another snapshot.
- [ ] Update `README.md` for Linux PipeWire, `pipewire-pulse`, `pactl` with JSON support, the shortcuts, and the meaning of the two fixed examples.
- [ ] Format and rerun the focused test, then carry out the [plan’s validation](../plans/plan-003-audio-device-listing.md#validation). Report automated and manual results separately.
