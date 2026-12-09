# Task 006-1 — Render device level and mute

- **Plan:** [SPEC-006 implementation plan](../plans/plan-006-audio-device-state-display.md)
- **Spec:** [SPEC-006](../specs/spec-006-audio-device-state-display.md), FR-001, FR-002, FR-004, AC-001, AC-003 (level and mute).
- **Files:** Modify `internal/tui/view.go` and `internal/tui/view_test.go`.
- **Dependency:** None; implement before 006-2.

## Interfaces

- **Consumes:** `audio.Device.Direction`, `LevelPercent *float64`, `Muted *bool`, and the existing `frameLayout`.
- **Produces:** Private helpers `deviceLevelLabel(device audio.Device) string`, `deviceMuteLabel(muted *bool) string`, and `deviceLevelBar(level *float64) string` in `view.go`. Keep `renderListing(m model, l frameLayout, rows int) string` unchanged for Task 006-2.

## Behavior

- Format valid levels with `strconv.FormatFloat(value, 'g', 6, 64)` followed by `%`: preserve common fractional values, allow scientific notation for extreme magnitudes, and normalize signed zero to `0%`. Treat nil, negative, NaN, and infinite levels as unknown for display only. Use `Volume: ` on outputs and `Gain: ` on inputs. Render mute independently from level using the exact labels from FR-002.
- For a known level, return a 20-cell bar: fill `round(min(level, 100) / 5)` cells with `█` and the remainder with `░`. An unknown level returns no bar. Saturate only the bar; never change the underlying value or hide the level of a muted device.
- Keep three compact rows (focus/name, mute, level) and no bar. In standard mode keep two rows, the existing spacing between device blocks, and a common 21-cell right column for mute and level. Reserve the bar's space even when absent, but render no bar glyphs for unknown. Use display-cell widths and keep the label column fixed independently of the name. Do not change the device-window capacity or the frame.

## Steps

- [ ] **Red — add table-driven `TestDeviceStateLabels`.** Render one device per case in both standard (`48×10`) and compact (`32×10`) views. After stripping ANSI, assert these exact label pairs and no `(example)` text:

  | Direction | Level | Mute | Level label | Mute label |
  | --- | --- | --- | --- | --- |
  | Output | `110` | `true` | `Volume: 110%` | `Muted` |
  | Input | `40.5` | `false` | `Gain: 40.5%` | `Unmuted` |
  | Input | `0` or negative zero | `false` | `Gain: 0%` | `Unmuted` |
  | Output | `nil` | `true` | `Volume: unknown` | `Muted` |
  | Input | `nil` | `nil` | `Gain: unknown` | `Mute unknown` |
  | Output | `25` | `nil` | `Volume: 25%` | `Mute unknown` |
  | Output | `-1`, `math.NaN()`, `math.Inf(1)`, or `math.Inf(-1)` | `false` | `Volume: unknown` | `Unmuted` |
  | Output | `math.MaxFloat64` | `false` | `Volume: 1.79769e+308%` | `Unmuted` |

  Check complete labels as trimmed fields, not suffix matches (`Muted` must not match `Unmuted`). In the standard cases check the exact sequences of 0, 5, or 20 `█` plus 20, 15, or 0 `░` for levels `0`, `25`, or `110`; check no `█` or `░` for unknown and a full bar for the finite extreme. In compact cases check no bar glyphs. Verify render height and maximum cell width using `ansi.StringWidth`.
- [ ] **Red — update layout regression tests.** In `TestCompactDeviceList`, keep the 100-device fixtures in both tabs and the `32×10` size; set visible output state to `25%`/unmuted and visible input state to `40.5%`/muted. Require both tabs, the selected item, complete direction-specific labels, badge, and final-row shortcuts, with no overflow. Add a 10,000-device case in each direction to force a two-line tab bar and repeat those assertions. Preserve the empty-tab cases. In `TestStandardDeviceColumns`, give the two devices levels `50%` and `nil` and opposite mute values. At `48×10` and `120×24`, check both level labels start in the same column as both mute labels, a blank row separates items, and the panel stays centered with no overflow. Check the exact half-filled bar for `50%` and no bar for nil.
- [ ] **Verify Red.** Run `go test ./internal/tui -run '^Test(DeviceStateLabels|CompactDeviceList|StandardDeviceColumns)$' -count=1`. Expect failures for the example labels or fixed bar, not compilation errors.
- [ ] **Green — render normalized state.** Add the three private helpers, using the same level validity check for label and bar, and use them in both `renderListing` branches while keeping existing styles. Do not touch discovery, navigation, or the default marker in this task.
- [ ] **Verify Green.** Repeat the focused command. Format edited Go files with `gofmt -w internal/tui/view.go internal/tui/view_test.go`, then run `go test ./internal/tui -count=1`. Expect PASS, including the existing sanitization and scrolling tests.

## Completion Criteria

- [ ] AC-001 and the level/mute portion of AC-003 are covered by deterministic view tests.
- [ ] Both layouts show actual state, not fixed examples, without changing the frame or navigation.
